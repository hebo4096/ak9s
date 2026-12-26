package tui

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hebo4096/ak9s/internal/azure"
	"github.com/hebo4096/ak9s/internal/releases"
)

type viewState int

const (
	viewList viewState = iota
	viewDetail
	viewReleaseDetail
	viewCommand
	viewConfirm
	viewSubscription
)

type listTab int

const (
	tabClusters listTab = iota
	tabReleases
	tabAvailableVersions
)

// Messages
type subsLoadedMsg struct {
	subs     []azure.Subscription
	userInfo azure.UserInfo
}

type clustersLoadedMsg struct {
	clusters []azure.Cluster
}

type errMsg struct {
	err error
}

type actionLogMsg struct {
	message string
}

type actionAllDoneMsg struct{}

type actionBatchDoneMsg struct {
	logs []string
}

type provisioningErrorMsg struct {
	clusterName string
	errorMsg    string
}

type tickMsg time.Time

type clusterDetailLoadedMsg struct {
	cluster azure.Cluster
}

type clusterDetailErrMsg struct {
	err error
}

type releasesLoadedMsg struct {
	items []releases.Release
	err   error
}

type versionsLoadedMsg struct {
	data versionTabData
	err  error
}

type operationsLoadedMsg struct {
	entries []azure.ClusterOperationLogEntry
	err     error
}

// Model is the main TUI model.
type Model struct {
	client           *azure.Client
	state            viewState
	list             listView
	detail           *detailView
	releaseDetail    *releaseDetailView
	loading          bool
	err              error
	width            int
	height           int
	commandBuf       string
	statusMsg        string
	logs             []string
	runningOps       int
	userInfo         azure.UserInfo
	subscriptions    []azure.Subscription
	completions      []string
	completionIdx    int
	confirmMsg       string
	pendingAction    func() (Model, tea.Cmd)
	selectedSub      string
	subCursor        int
	showHelp         bool
	listTab          listTab
	releases         releasesView
	releasesLoading  bool
	releasesErr      error
	hasNewReleases   bool
	versions         availableVersionsView
	versionsLoading  bool
	versionsErr      error
	versionsLocation string
	versionsSub      string
	regionPicker     regionPicker
}

// New creates a new TUI model.
func New(client *azure.Client) Model {
	return Model{
		client:  client,
		loading: true,
		width:   120,
		height:  30,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(m.loadSubscriptions, listenForSigInt())
}

func (m Model) tickCmd() tea.Cmd {
	return tea.Tick(30*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case sigIntMsg:
		return m.handleSigInt()

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.height = msg.Height
		if m.detail != nil {
			m.detail.maxLines = msg.Height - 14
		}
		if m.releaseDetail != nil {
			m.releaseDetail.maxLines = msg.Height - 14
		}
		return m, nil

	case subsLoadedMsg:
		m.loading = false
		m.subscriptions = msg.subs
		m.userInfo = msg.userInfo
		if len(msg.subs) == 1 {
			// Only one subscription, skip selection
			m.selectedSub = msg.subs[0].ID
			m.state = viewList
			m.loading = true
			return m, tea.Batch(m.loadSelectedClusters, m.tickCmd())
		}
		m.state = viewSubscription
		m.subCursor = 0
		return m, nil

	case clustersLoadedMsg:
		m.loading = false
		cursor := m.list.cursor
		page := m.list.page
		m.list = newListView(msg.clusters)
		m.list.height = m.height
		if cursor < len(msg.clusters) {
			m.list.cursor = cursor
			m.list.page = page
		}
		var cmds []tea.Cmd
		if len(m.releases.items) == 0 && !m.releasesLoading {
			m.releasesLoading = true
			cmds = append(cmds, m.loadReleases())
		}
		if m.detail != nil && m.state == viewDetail {
			key := m.detail.cluster.Name + "/" + m.detail.cluster.ResourceGroup
			for _, c := range msg.clusters {
				if c.Name+"/"+c.ResourceGroup == key {
					if !m.detail.loadingDetail {
						m.detail.loadingDetail = true
					}
					cmds = append(cmds, m.loadClusterDetail(c))
					break
				}
			}
		}
		if len(cmds) > 0 {
			return m, tea.Batch(cmds...)
		}
		return m, nil

	case clusterDetailLoadedMsg:
		if m.detail != nil {
			key := msg.cluster.Name + "/" + msg.cluster.ResourceGroup
			expect := m.detail.cluster.Name + "/" + m.detail.cluster.ResourceGroup
			if key != expect {
				return m, nil
			}
			prevTab := m.detail.tab
			m.detail.loadingDetail = false
			m.detail.detailErr = ""
			m.detail.cluster = msg.cluster
			m.detail.tab = prevTab
			m.detail.clampTab()
			m.detail.opsEntries = nil
			m.detail.opsErr = ""
			m.detail.opsFetched = false
			if m.detail.search.query != "" {
				m.detail.search.reapply(m.detail.buildLines(m.width))
				m.detail.search.scrollToMatch(&m.detail.scroll, m.detailScrollViewportLines())
			}
		}
		return m, nil

	case clusterDetailErrMsg:
		if m.detail != nil {
			m.detail.loadingDetail = false
			m.detail.detailErr = msg.err.Error()
		}
		return m, nil

	case operationsLoadedMsg:
		if m.detail != nil {
			m.detail.opsLoading = false
			m.detail.opsFetched = true
			if msg.err != nil {
				m.detail.opsErr = msg.err.Error()
				return m, nil
			}
			m.detail.opsErr = ""
			m.detail.opsEntries = msg.entries
		}
		return m, nil

	case versionsLoadedMsg:
		m.versionsLoading = false
		if msg.err != nil {
			m.versionsErr = msg.err
			return m, nil
		}
		m.versionsErr = nil
		m.versions.data = msg.data
		return m, nil

	case releasesLoadedMsg:
		m.releasesLoading = false
		if msg.err != nil {
			m.releasesErr = msg.err
			return m, nil
		}
		m.releasesErr = nil
		cursor := m.releases.cursor
		m.releases = newReleasesView(msg.items)
		m.releases.height = m.height
		if cursor < len(msg.items) {
			m.releases.cursor = cursor
		}
		if m.releaseDetail != nil && m.state == viewReleaseDetail {
			tag := m.releaseDetail.release.TagName
			for _, r := range msg.items {
				if r.TagName == tag {
					m.releaseDetail.release = r
					break
				}
			}
			if m.releaseDetail.search.query != "" {
				m.releaseDetail.search.reapply(m.releaseDetail.buildLines(m.width))
				m = m.releaseDetailScrollToMatch()
			}
		}
		if len(msg.items) > 0 {
			seen := readLastSeenRelease()
			if msg.items[0].TagName != seen {
				m.hasNewReleases = true
			}
		}
		return m, nil

	case tickMsg:
		if !m.loading && m.runningOps == 0 && m.state != viewSubscription && m.state != viewReleaseDetail {
			return m, tea.Batch(m.loadSelectedClusters, m.tickCmd())
		}
		return m, m.tickCmd()

	case actionLogMsg:
		m.logs = append(m.logs, msg.message)
		if len(m.logs) > 10 {
			m.logs = m.logs[len(m.logs)-10:]
		}
		return m, nil

	case actionBatchDoneMsg:
		// Preserve existing logs (e.g., "Executed" entry) and append batch results
		m.logs = append(m.logs, msg.logs...)
		m.runningOps--
		if m.runningOps <= 0 {
			m.runningOps = 0
			m.loading = true
			return m, m.loadSelectedClusters
		}
		return m, nil

	case actionAllDoneMsg:
		m.runningOps--
		if m.runningOps <= 0 {
			m.runningOps = 0
			m.loading = true
			return m, m.loadSelectedClusters
		}
		return m, nil

	case errMsg:
		m.loading = false
		m.err = msg.err
		return m, nil

	case provisioningErrorMsg:
		if m.detail != nil && m.detail.cluster.Name == msg.clusterName {
			m.detail.cluster.ProvisioningError = msg.errorMsg
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// Subscription selection mode
	if m.state == viewSubscription {
		switch msg.String() {
		case "up", "k":
			if m.subCursor > 0 {
				m.subCursor--
			}
		case "down", "j":
			if m.subCursor < len(m.subscriptions)-1 {
				m.subCursor++
			}
		case "enter", " ":
			if m.subCursor < len(m.subscriptions) {
				m.selectedSub = m.subscriptions[m.subCursor].ID
				m.state = viewList
				m.loading = true
				return m, tea.Batch(m.loadSelectedClusters, m.tickCmd())
			}
		case "ctrl+c":
			return m, tea.Quit
		}
		return m, nil
	}

	// Confirmation mode
	if m.state == viewConfirm {
		switch msg.String() {
		case "y", "Y":
			if m.pendingAction != nil {
				result, cmd := m.pendingAction()
				result.state = viewList
				result.confirmMsg = ""
				result.pendingAction = nil
				return result, cmd
			}
			m.state = viewList
			return m, nil
		case "n", "N", "esc":
			m.state = viewList
			m.confirmMsg = ""
			m.pendingAction = nil
			m.statusMsg = "Delete cancelled."
			return m, nil
		case "ctrl+c":
			return m, tea.Quit
		}
		return m, nil
	}

	// Command input mode
	if m.state == viewCommand {
		return m.handleCommandKey(msg)
	}

	if m.regionPicker.active {
		if msg.String() == "tab" && m.state == viewList {
			m.regionPicker.close()
			return m.toggleListTab()
		}
		return m.handleRegionPickerKey(msg)
	}

	if m.state == viewDetail && m.detail != nil && m.detail.search.inputActive {
		lines := m.detail.buildLines(m.terminalWidth())
		maxLines := m.clusterDetailMaxLines(lines, m.detail.scroll)
		return m.handleScrollableSearchInput(msg, func(width int) []string {
			return m.detail.buildLines(width)
		}, &m.detail.search, &m.detail.scroll, maxLines, nil)
	}
	if m.state == viewReleaseDetail && m.releaseDetail != nil && m.releaseDetail.search.inputActive {
		return m.handleScrollableSearchInput(msg, func(width int) []string {
			return m.releaseDetail.buildLines(width)
		}, &m.releaseDetail.search, &m.releaseDetail.scroll, m.releaseDetailScrollViewportLines(), func(m Model) Model {
			return m.releaseDetailScrollToMatch()
		})
	}

	if keyIsCtrlC(msg) {
		return m.handleCtrlC(msg)
	}

	if keyIsSlash(msg) {
		if m.state == viewDetail && m.detail != nil {
			m.detail.search.begin(false)
			return m, nil
		}
		if m.state == viewReleaseDetail && m.releaseDetail != nil {
			m.releaseDetail.search.begin(false)
			return m, nil
		}
		if m.state == viewList && m.listTab == tabAvailableVersions {
			m.openVersionsRegionPicker()
			return m, nil
		}
		if m.state == viewList && m.listTab == tabClusters {
			m.state = viewCommand
			m.commandBuf = "/"
			m.statusMsg = ""
			return m, nil
		}
	}
	if keyIsQuestion(msg) {
		if m.state == viewDetail && m.detail != nil {
			m.detail.search.begin(true)
			return m, nil
		}
		if m.state == viewReleaseDetail && m.releaseDetail != nil {
			m.releaseDetail.search.begin(true)
			return m, nil
		}
	}

	switch msg.String() {
	case "q":
		if m.state == viewReleaseDetail {
			m.state = viewList
			m.listTab = tabReleases
			return m, nil
		}
		if m.state == viewDetail {
			m.state = viewList
			return m, nil
		}
		return m, tea.Quit

	case "tab":
		if m.state == viewList {
			return m.toggleListTab()
		}
		if m.state == viewDetail && m.detail != nil {
			m.detail.cycleTab(1)
			return m, nil
		}
		return m, nil

	case "n":
		if m.state == viewDetail && m.detail != nil && m.detail.search.query != "" {
			m.detail.search.repeat(false)
			m.detail.search.scrollToMatch(&m.detail.scroll, m.detailScrollViewportLines())
			return m, nil
		}
		if m.state == viewReleaseDetail && m.releaseDetail != nil && m.releaseDetail.search.query != "" {
			m.releaseDetail.search.repeat(false)
			m = m.releaseDetailScrollToMatch()
			return m, nil
		}

	case "N":
		if m.state == viewDetail && m.detail != nil && m.detail.search.query != "" {
			m.detail.search.repeat(true)
			m.detail.search.scrollToMatch(&m.detail.scroll, m.detailScrollViewportLines())
			return m, nil
		}
		if m.state == viewReleaseDetail && m.releaseDetail != nil && m.releaseDetail.search.query != "" {
			m.releaseDetail.search.repeat(true)
			m = m.releaseDetailScrollToMatch()
			return m, nil
		}

	case "up", "k":
		switch m.state {
		case viewList:
			switch m.listTab {
			case tabReleases:
				m.releases.up()
			case tabAvailableVersions:
				m.versions.up()
			default:
				m.list.up()
			}
		case viewDetail:
			m = m.clusterDetailScrollStep(-1)
		case viewReleaseDetail:
			m = m.releaseDetailScrollStep(-1)
		}

	case "down", "j":
		switch m.state {
		case viewList:
			switch m.listTab {
			case tabReleases:
				m.releases.down()
			case tabAvailableVersions:
				m.versions.down()
			default:
				m.list.down()
			}
		case viewDetail:
			m = m.clusterDetailScrollStep(1)
		case viewReleaseDetail:
			m = m.releaseDetailScrollStep(1)
		}

	case "enter":
		if m.state == viewList && m.listTab == tabReleases {
			if selected := m.releases.selected(); selected != nil {
				rd := newReleaseDetailView(*selected)
				rd.maxLines = m.height - 14
				m.releaseDetail = &rd
				m.state = viewReleaseDetail
				m.showHelp = false
			}
		}
		if m.state == viewList && m.listTab == tabClusters {
			if selected := m.list.selected(); selected != nil {
				d := newDetailView(*selected)
				d.loadingDetail = true
				m.detail = &d
				m.detail.maxLines = m.height - 2
				m.state = viewDetail
				m.showHelp = false
				return m, m.loadClusterDetail(*selected)
			}
		}

	case "esc", "backspace":
		if m.vimSearchEngaged() {
			return m.clearVimSearch()
		}
		if m.state == viewDetail {
			m.state = viewList
			return m, nil
		}
		if m.state == viewReleaseDetail {
			m.state = viewList
			m.listTab = tabReleases
			return m, nil
		}

	case "r":
		if m.state == viewList {
			switch m.listTab {
			case tabReleases:
				m.releasesLoading = true
				m.releasesErr = nil
				return m, m.loadReleases()
			case tabAvailableVersions:
				loc, sub := m.versionsQueryContext()
				if loc == "" {
					m.openVersionsRegionPicker()
					return m, nil
				}
				if sub == "" {
					m.versionsErr = fmt.Errorf("no subscription selected")
					return m, nil
				}
				m.versionsLoading = true
				m.versionsErr = nil
				return m, m.loadRegionVersions(sub, loc)
			default:
				m.loading = true
				m.statusMsg = ""
				return m, m.loadSelectedClusters
			}
		}
		if m.state == viewDetail && m.detail != nil {
			if m.detail.isOperationsTab() {
				m.detail.opsLoading = true
				m.detail.opsErr = ""
				return m, m.loadClusterOperationLogs()
			}
			m.detail.loadingDetail = true
			m.detail.detailErr = ""
			return m, m.loadClusterDetail(m.detail.cluster)
		}
		if m.state == viewReleaseDetail {
			m.releasesLoading = true
			m.releasesErr = nil
			return m, m.loadReleases()
		}

	case "p":
		if m.state == viewList && m.listTab == tabClusters {
			m.list.nextPage()
		}

	case "P":
		if m.state == viewList && m.listTab == tabClusters {
			m.list.prevPage()
		}
	}

	return m, nil
}

func (m Model) executeCommand() (tea.Model, tea.Cmd) {
	cmd := m.commandBuf
	m.state = viewList
	m.commandBuf = ""
	m.showHelp = false

	// /help command
	if cmd == "/help" {
		m.statusMsg = ""
		m.showHelp = true
		return m, nil
	}

	// /switch command - switch subscription
	if cmd == "/switch" {
		m.state = viewSubscription
		m.subCursor = 0
		return m, nil
	}

	// /stop /bulk - stop all clusters in parallel
	if cmd == "/stop /bulk" {
		clusters := m.list.clusters
		if len(clusters) == 0 {
			m.statusMsg = "No clusters to stop"
			return m, nil
		}
		m.runningOps++
		m.logs = []string{fmt.Sprintf("[%s] Executed: %s", time.Now().Format("2006/01/02 15:04:05"), cmd)}
		return m, m.runParallel("Stopping", clusters, func(ctx context.Context, c azure.Cluster) error {
			return m.client.StopCluster(ctx, c.SubscriptionID, c.ResourceGroup, c.Name)
		})
	}

	// /delete /bulk - delete all clusters in parallel
	if cmd == "/delete /bulk" || cmd == "/delete /bulk /r" {
		deleteRG := strings.HasSuffix(cmd, " /r")
		clusters := m.list.clusters
		if len(clusters) == 0 {
			m.statusMsg = "No clusters to delete"
			return m, nil
		}
		names := make([]string, len(clusters))
		for i, c := range clusters {
			names[i] = c.Name + "/" + c.ResourceGroup
		}
		var confirmLines []string
		confirmLines = append(confirmLines, "")
		if deleteRG {
			confirmLines = append(confirmLines, fmt.Sprintf("  The following %d cluster(s) and their resource groups will be deleted:", len(clusters)))
		} else {
			confirmLines = append(confirmLines, fmt.Sprintf("  The following %d cluster(s) will be deleted:", len(clusters)))
		}
		confirmLines = append(confirmLines, "")
		for _, name := range names {
			confirmLines = append(confirmLines, "    • "+name)
		}
		if deleteRG {
			confirmLines = append(confirmLines, "")
			confirmLines = append(confirmLines, "  ⚠ Resource groups will also be deleted!")
			others := m.findOtherClustersInRGs(clusters)
			if len(others) > 0 {
				confirmLines = append(confirmLines, "")
				confirmLines = append(confirmLines, "  The following AKS clusters in the same resource groups will also be deleted:")
				for rg, names := range others {
					for _, name := range names {
						confirmLines = append(confirmLines, fmt.Sprintf("    • %s/%s", name, rg))
					}
				}
			}
		}
		confirmLines = append(confirmLines, "")
		confirmLines = append(confirmLines, "  Do you really want to execute this? (y/n)")
		m.state = viewConfirm
		m.confirmMsg = strings.Join(confirmLines, "\n")
		m.pendingAction = func() (Model, tea.Cmd) {
			m.runningOps++
			m.logs = []string{fmt.Sprintf("[%s] Executed: %s", time.Now().Format("2006/01/02 15:04:05"), cmd)}
			if deleteRG {
				return m, m.runParallel("Deleting (with RG)", clusters, func(ctx context.Context, c azure.Cluster) error {
					return m.client.DeleteResourceGroup(ctx, c.SubscriptionID, c.ResourceGroup)
				})
			}
			return m, m.runParallel("Deleting", clusters, func(ctx context.Context, c azure.Cluster) error {
				return m.client.DeleteCluster(ctx, c.SubscriptionID, c.ResourceGroup, c.Name)
			})
		}
		return m, nil
	}

	// /start NAME/RG, /stop NAME/RG, /delete NAME/RG [/r]
	if strings.HasPrefix(cmd, "/start ") || strings.HasPrefix(cmd, "/stop ") || strings.HasPrefix(cmd, "/delete ") {
		parts := strings.SplitN(cmd, " ", 2)
		action := parts[0]
		args := strings.Fields(parts[1])

		// Check for /r flag in /delete
		deleteRG := false
		if action == "/delete" {
			var filteredArgs []string
			for _, a := range args {
				if a == "/r" {
					deleteRG = true
				} else {
					filteredArgs = append(filteredArgs, a)
				}
			}
			args = filteredArgs
		}

		var targets []azure.Cluster
		var notFound []string
		for _, arg := range args {
			argParts := strings.SplitN(arg, "/", 2)
			if len(argParts) != 2 || argParts[0] == "" || argParts[1] == "" {
				m.statusMsg = fmt.Sprintf("Invalid format: %s. Usage: %s NAME/RG [NAME/RG ...]", arg, action)
				return m, nil
			}
			found := false
			for _, c := range m.list.clusters {
				if strings.EqualFold(c.Name, argParts[0]) && strings.EqualFold(c.ResourceGroup, argParts[1]) {
					targets = append(targets, c)
					found = true
					break
				}
			}
			if !found {
				notFound = append(notFound, arg)
			}
		}
		if len(notFound) > 0 {
			m.statusMsg = fmt.Sprintf("Cluster(s) not found: %s", strings.Join(notFound, ", "))
			return m, nil
		}
		if len(targets) == 0 {
			m.statusMsg = "No targets specified"
			return m, nil
		}

		actionLabel := "Starting"
		actionFn := func(ctx context.Context, c azure.Cluster) error {
			return m.client.StartCluster(ctx, c.SubscriptionID, c.ResourceGroup, c.Name)
		}
		switch action {
		case "/stop":
			actionLabel = "Stopping"
			actionFn = func(ctx context.Context, c azure.Cluster) error {
				return m.client.StopCluster(ctx, c.SubscriptionID, c.ResourceGroup, c.Name)
			}
		case "/delete":
			// Show confirmation for delete
			names := make([]string, len(targets))
			for i, t := range targets {
				names[i] = t.Name + "/" + t.ResourceGroup
			}
			var confirmLines []string
			confirmLines = append(confirmLines, "")
			if deleteRG {
				confirmLines = append(confirmLines, fmt.Sprintf("  The following %d cluster(s) and their resource groups will be deleted:", len(targets)))
			} else {
				confirmLines = append(confirmLines, fmt.Sprintf("  The following %d cluster(s) will be deleted:", len(targets)))
			}
			confirmLines = append(confirmLines, "")
			for _, name := range names {
				confirmLines = append(confirmLines, "    • "+name)
			}
			if deleteRG {
				confirmLines = append(confirmLines, "")
				confirmLines = append(confirmLines, "  ⚠ Resource groups will also be deleted!")
				others := m.findOtherClustersInRGs(targets)
				if len(others) > 0 {
					confirmLines = append(confirmLines, "")
					confirmLines = append(confirmLines, "  The following AKS clusters in the same resource groups will also be deleted:")
					for rg, clusterNames := range others {
						for _, name := range clusterNames {
							confirmLines = append(confirmLines, fmt.Sprintf("    • %s/%s", name, rg))
						}
					}
				}
			}
			confirmLines = append(confirmLines, "")
			confirmLines = append(confirmLines, "  Do you really want to execute this? (y/n)")
			m.state = viewConfirm
			m.confirmMsg = strings.Join(confirmLines, "\n")
			finalTargets := targets
			m.pendingAction = func() (Model, tea.Cmd) {
				m.runningOps++
				m.logs = []string{fmt.Sprintf("[%s] Executed: %s", time.Now().Format("2006/01/02 15:04:05"), cmd)}
				if deleteRG {
					return m, m.runParallel("Deleting (with RG)", finalTargets, func(ctx context.Context, c azure.Cluster) error {
						return m.client.DeleteResourceGroup(ctx, c.SubscriptionID, c.ResourceGroup)
					})
				}
				return m, m.runParallel("Deleting", finalTargets, func(ctx context.Context, c azure.Cluster) error {
					return m.client.DeleteCluster(ctx, c.SubscriptionID, c.ResourceGroup, c.Name)
				})
			}
			return m, nil
		}

		m.runningOps++
		m.logs = []string{fmt.Sprintf("[%s] Executed: %s", time.Now().Format("2006/01/02 15:04:05"), cmd)}
		return m, m.runParallel(actionLabel, targets, actionFn)
	}

	m.statusMsg = fmt.Sprintf("Unknown command: %s (type /help for usage)", cmd)
	return m, nil
}

// findOtherClustersInRGs finds clusters in the same resource groups that are NOT in the target list.
func (m Model) findOtherClustersInRGs(targets []azure.Cluster) map[string][]string {
	targetRGs := make(map[string]bool)
	targetKeys := make(map[string]bool)
	for _, t := range targets {
		targetRGs[strings.ToLower(t.ResourceGroup)] = true
		targetKeys[strings.ToLower(t.Name)+"/"+strings.ToLower(t.ResourceGroup)] = true
	}

	others := make(map[string][]string)
	for _, c := range m.list.clusters {
		rgLower := strings.ToLower(c.ResourceGroup)
		key := strings.ToLower(c.Name) + "/" + rgLower
		if targetRGs[rgLower] && !targetKeys[key] {
			others[c.ResourceGroup] = append(others[c.ResourceGroup], c.Name)
		}
	}
	return others
}

// runParallel runs an action on multiple clusters concurrently, sending log messages via a tea.Program.
func (m Model) runParallel(actionLabel string, clusters []azure.Cluster, fn func(context.Context, azure.Cluster) error) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		type result struct {
			label string
			err   error
		}
		resCh := make(chan result, len(clusters))

		var wg sync.WaitGroup
		for _, c := range clusters {
			wg.Add(1)
			go func(c azure.Cluster) {
				defer wg.Done()
				label := fmt.Sprintf("%s/%s", c.Name, c.ResourceGroup)
				err := fn(ctx, c)
				resCh <- result{label: label, err: err}
			}(c)
		}

		go func() {
			wg.Wait()
			close(resCh)
		}()

		now := time.Now().Format("2006/01/02 15:04:05")
		var logs []string
		for _, c := range clusters {
			logs = append(logs, fmt.Sprintf("[%s] ⏳ %s %s/%s ...", now, actionLabel, c.Name, c.ResourceGroup))
		}

		successes := 0
		failures := 0
		for r := range resCh {
			t := time.Now().Format("2006/01/02 15:04:05")
			if r.err != nil {
				logs = append(logs, fmt.Sprintf("[%s] ✗ %s %s failed: %v", t, actionLabel, r.label, r.err))
				failures++
			} else {
				logs = append(logs, fmt.Sprintf("[%s] ✓ %s %s done", t, actionLabel, r.label))
				successes++
			}
		}

		t := time.Now().Format("2006/01/02 15:04:05")
		logs = append(logs, fmt.Sprintf("[%s] Completed: %d succeeded, %d failed", t, successes, failures))

		return actionBatchDoneMsg{logs: logs}
	}
}

func (m *Model) tabComplete() {
	// Build completions on first tab press
	if m.completions == nil {
		m.completions = m.buildCompletions()
		m.completionIdx = 0
		if len(m.completions) == 0 {
			return
		}
		m.commandBuf = m.completions[0]
		return
	}

	// Cycle through completions on subsequent tab presses
	if len(m.completions) == 0 {
		return
	}
	m.completionIdx = (m.completionIdx + 1) % len(m.completions)
	m.commandBuf = m.completions[m.completionIdx]
}

func (m *Model) buildCompletions() []string {
	buf := m.commandBuf

	// Base commands
	baseCommands := []string{"/start", "/stop", "/stop /bulk", "/delete", "/delete /bulk", "/delete /bulk /r", "/switch", "/help"}

	// If just typing the command prefix, complete commands
	if !strings.Contains(buf, " ") || buf == "/stop " || buf == "/stop /b" || buf == "/delete " || buf == "/delete /b" {
		var matches []string
		for _, cmd := range baseCommands {
			if strings.HasPrefix(cmd, buf) {
				matches = append(matches, cmd)
			}
		}
		if len(matches) > 0 {
			return matches
		}
	}

	// If typing /start or /stop with a space, complete with cluster NAME/RG
	if strings.HasPrefix(buf, "/start ") || (strings.HasPrefix(buf, "/stop ") && !strings.HasPrefix(buf, "/stop /")) || (strings.HasPrefix(buf, "/delete ") && !strings.HasPrefix(buf, "/delete /")) {
		parts := strings.SplitN(buf, " ", 2)
		prefix := parts[0]
		arg := ""
		if len(parts) > 1 {
			arg = parts[1]
		}

		var matches []string
		for _, c := range m.list.clusters {
			candidate := c.Name + "/" + c.ResourceGroup
			if arg == "" || strings.HasPrefix(strings.ToLower(candidate), strings.ToLower(arg)) {
				matches = append(matches, prefix+" "+candidate)
			}
		}
		return matches
	}

	return nil
}

func (m Model) renderSubscriptionView() string {
	var b strings.Builder

	b.WriteString(sectionStyle.Render("Select Subscription"))
	b.WriteString("\n")
	b.WriteString(statusStyle.Render(strings.Repeat("─", 90)))
	b.WriteString("\n")
	b.WriteString(statusStyle.Render("  Select a subscription to manage AKS clusters:"))
	b.WriteString("\n\n")

	for i, sub := range m.subscriptions {
		cursor := "  "
		if i == m.subCursor {
			cursor = "> "
		}
		line := fmt.Sprintf("%s%s (%s)", cursor, sub.Name, sub.ID)
		if i == m.subCursor {
			b.WriteString(selectedItemStyle.Render(line))
		} else {
			b.WriteString(statusStyle.Render(line))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("↑/k: up | ↓/j: down | enter/space: select | ctrl+c: quit"))
	return b.String()
}

const ak9sLogo = `    _    _  ___   ____
   / \  | |/ / _ \/ ___|
  / _ \ | ' / (_) \___ \
 / ___ \| . \ \__,|___) |
/_/   \_\_|\_\  /_/|____/`

func renderLogo() string {
	logo := logoStyle.Render(ak9sLogo)
	tagline := statusStyle.Render("  Manage your AKS Clusters")
	return lipgloss.JoinHorizontal(lipgloss.Center, logo, "  ", tagline)
}

func (m Model) renderHeader() string {
	var b strings.Builder
	b.WriteString(renderLogo())
	b.WriteString("\n")

	line := strings.Repeat("─", 90)

	b.WriteString(sectionStyle.Render("Azure Environment"))
	b.WriteString("\n")
	b.WriteString(statusStyle.Render(line))
	b.WriteString("\n")

	// Show the selected subscription
	for _, sub := range m.subscriptions {
		if sub.ID == m.selectedSub {
			b.WriteString(statusStyle.Render(fmt.Sprintf("   Subscription: %s (%s)", sub.Name, sub.ID)))
			b.WriteString("\n")
			tid := sub.TenantID
			if tid == "" {
				tid = m.userInfo.TenantID
			}
			if tid != "" {
				b.WriteString(statusStyle.Render(fmt.Sprintf("   Tenant ID:    %s", tid)))
				b.WriteString("\n")
			}
			break
		}
	}

	b.WriteString(statusStyle.Render(fmt.Sprintf("   User:         %s (%s)", m.userInfo.UPN, m.userInfo.Name)))
	b.WriteString("\n")
	b.WriteString(statusStyle.Render(line))
	b.WriteString("\n")
	return b.String()
}

func (m Model) loadingStatusText() string {
	if len(m.subscriptions) == 0 {
		return "  Loading subscriptions...  (authenticating with Azure)"
	}
	return "  Loading AKS clusters...  (authenticating with Azure)"
}

func (m Model) View() string {
	if m.loading && m.state != viewSubscription {
		return renderLogo() + "\n\n" + statusStyle.Render(m.loadingStatusText())
	}

	if m.err != nil {
		return renderLogo() + "\n\n" +
			stoppedStyle.Render("  Error: "+m.err.Error()) + "\n\n" +
			helpStyle.Render("r: retry | q: quit")
	}

	header := m.renderHeader()

	var view string
	switch m.state {
	case viewDetail:
		w := m.terminalWidth()
		tabs := m.detail.renderTabBar(w)
		lines := m.detail.buildLines(w)
		budget := m.detailScrollBudget(header)
		m.detail.clampScrollWithBudget(w, lines, budget, &m.detail.search)
		maxLines := pickMaxLogicalLines(lines, m.detail.scroll, w, budget)
		body := header + tabs + m.detail.renderWithMaxLines(w, maxLines)
		if p := m.detail.search.prompt(); p != "" {
			body += "\n" + p
		} else if s := searchStatusLine(&m.detail.search); s != "" {
			body += "\n" + s
		}
		return body
	case viewReleaseDetail:
		if m.releaseDetail == nil {
			return fitToHeight(header+statusStyle.Render("  No release selected"), m.width, m.height)
		}
		w := m.terminalWidth()
		meta := m.releaseDetail.metaBlock(w)
		scrollLines := m.releaseDetail.scrollableLines(w)
		budget := m.releaseDetailScrollBudget(header)
		m.releaseDetail.clampScrollWithBudget(w, scrollLines, budget, &m.releaseDetail.search)
		maxLines := pickMaxLogicalLines(scrollLines, m.releaseDetail.scroll, w, budget)
		body := header + meta + "\n" + m.releaseDetail.renderScrollableWithMaxLines(w, maxLines)
		if p := m.releaseDetail.search.prompt(); p != "" {
			body += "\n" + p
		} else if s := searchStatusLine(&m.releaseDetail.search); s != "" {
			body += "\n" + s
		}
		return body
	case viewSubscription:
		return renderLogo() + "\n\n" + m.renderSubscriptionView()
	case viewCommand:
		view = header + m.renderListTabs() + m.renderListBody()
		view += "\n" + commandStyle.Render(m.commandBuf+"█")
		view += "  " + helpStyle.Render("tab: complete | enter: execute | esc/ctrl+c: cancel | paste: supported")
	case viewConfirm:
		view = header + m.renderListTabs() + m.renderListBody()
		view += "\n" + stoppedStyle.Render(m.confirmMsg)
	default:
		view = header + m.renderListTabs() + m.renderListBody()
	}

	if m.regionPicker.active && m.state == viewList && m.listTab == tabAvailableVersions {
		view += m.renderRegionPicker(m.width)
	}

	if m.statusMsg != "" {
		view += "\n" + statusMsgStyle.Render("  "+m.statusMsg)
	}

	// Help section (above Operation Logs)
	var helpSection string
	if m.showHelp {
		helpSection += statusStyle.Render(strings.Repeat("─", 90)) + "\n"
		helpSection += statusStyle.Render("  Available Commands:") + "\n"
		helpSection += statusStyle.Render("    /help                  Show this help") + "\n"
		helpSection += statusStyle.Render("    /switch                Switch subscription") + "\n"
		helpSection += statusStyle.Render("    /start NAME/RG         Start a cluster") + "\n"
		helpSection += statusStyle.Render("    /stop  NAME/RG         Stop a cluster") + "\n"
		helpSection += statusStyle.Render("    /delete NAME/RG        Delete a cluster") + "\n"
		helpSection += statusStyle.Render("    /delete NAME/RG /r     Delete cluster + RG") + "\n"
		helpSection += statusStyle.Render("    /stop  /bulk           Stop all clusters") + "\n"
		helpSection += statusStyle.Render("    /delete /bulk          Delete all clusters") + "\n"
		helpSection += statusStyle.Render("    /delete /bulk /r       Delete all + RGs") + "\n"
		helpSection += statusStyle.Render("  Multiple: /start N1/RG1 N2/RG2") + "\n"
		helpSection += statusStyle.Render("  Tab: command & cluster name completion") + "\n"
		helpSection += helpStyle.Render("  Press any key to close")
	}

	// Build the Operation Logs section
	var logsSection string
	logsSection += sectionStyle.Render("Operation Logs")
	logsSection += "\n" + statusStyle.Render(strings.Repeat("─", 90))

	if len(m.logs) > 0 {
		for _, log := range m.logs {
			logsSection += "\n" + statusStyle.Render("  "+log)
		}
	}

	if m.runningOps > 0 {
		logsSection += "\n" + statusStyle.Render("  (processing...)")
	}

	// Calculate padding to push Operation Logs to a fixed position
	viewLines := countVisualLines(view, m.width)
	helpLines := 0
	if helpSection != "" {
		helpLines = countVisualLines(helpSection, m.width)
	}
	logsLines := countVisualLines(logsSection, m.width)
	totalUsed := viewLines + helpLines + logsLines
	padding := m.height - totalUsed
	if padding < 1 {
		padding = 1
	}
	view += strings.Repeat("\n", padding)
	if helpSection != "" {
		view += helpSection + "\n"
	}
	view += logsSection

	return fitToHeight(view, m.width, m.height)
}

func (m Model) handleScrollableSearchInput(
	msg tea.KeyMsg,
	buildLines func(int) []string,
	search *vimSearcher,
	scroll *int,
	maxLines int,
	onCommit func(Model) Model,
) (tea.Model, tea.Cmd) {
	if keyIsCtrlC(msg) || msg.String() == "esc" {
		search.cancelInput()
		return m, nil
	}
	if keyIsSlash(msg) {
		search.begin(false)
		return m, nil
	}
	if keyIsQuestion(msg) {
		search.begin(true)
		return m, nil
	}
	if keyIsEnter(msg) {
		search.inputActive = false
		lines := buildLines(m.width)
		search.commit(lines)
		if onCommit != nil {
			return onCommit(m), nil
		}
		search.scrollToMatch(scroll, maxLines)
		return m, nil
	}
	search.handleInput(msg)
	return m, nil
}

func (m *Model) handleCommandKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if keyIsCtrlC(msg) {
		return m.cancelCommandMode()
	}
	switch msg.String() {
	case "esc":
		m.state = viewList
		m.commandBuf = ""
		m.completions = nil
		m.completionIdx = 0
		return m, nil
	case "enter":
		m.completions = nil
		m.completionIdx = 0
		return m.executeCommand()
	case "tab":
		m.tabComplete()
		return m, nil
	case "backspace":
		if len(m.commandBuf) > 0 {
			runes := []rune(m.commandBuf)
			m.commandBuf = string(runes[:len(runes)-1])
		}
		m.completions = nil
		m.completionIdx = 0
		if len(m.commandBuf) == 0 {
			m.state = viewList
		}
		return m, nil
	default:
		if text, ok := keyMsgInsertText(msg); ok {
			m.commandBuf += text
			m.completions = nil
			m.completionIdx = 0
		}
		return m, nil
	}
}

func (m Model) renderListTabs() string {
	var b strings.Builder
	b.WriteString(" ")
	writeListTab(&b, m.listTab == tabClusters, "Clusters")
	b.WriteString(statusStyle.Render(" │ "))
	writeListTab(&b, m.listTab == tabReleases, releasesTabLabel(m.hasNewReleases))
	b.WriteString(statusStyle.Render(" │ "))
	writeListTab(&b, m.listTab == tabAvailableVersions, listTabLabelAvailableVersions)
	b.WriteString("\n")
	b.WriteString(statusStyle.Render(strings.Repeat("─", min(m.width, 120))))
	b.WriteString("\n")
	return b.String()
}

func writeListTab(b *strings.Builder, selected bool, label string) {
	if selected {
		b.WriteString(selectedItemStyle.Render("[" + label + "]"))
	} else {
		b.WriteString(itemStyle.Render(" " + label + " "))
	}
}

func releasesTabLabel(hasNew bool) string {
	if hasNew {
		return listTabLabelAKSReleases + " " + runningStyle.Render("●") + " New"
	}
	return listTabLabelAKSReleases
}

func (m Model) renderListBody() string {
	switch m.listTab {
	case tabReleases:
		if m.releasesLoading && len(m.releases.items) == 0 {
			return statusStyle.Render("  Loading AKS releases from GitHub...") + "\n"
		}
		if m.releasesErr != nil {
			return stoppedStyle.Render("  "+m.releasesErr.Error()) + "\n" + helpStyle.Render("r: retry | "+helpSwitchTab+" | q: quit")
		}
		return m.releases.render(m.width)
	case tabAvailableVersions:
		loc, _ := m.versionsQueryContext()
		if loc == "" {
			return statusStyle.Render("  Pick a region to check available versions.") + "\n"
		}
		if m.versionsLoading && m.versions.data.locationKey != loc {
			return statusStyle.Render("  Loading Kubernetes versions for "+loc+"...") + "\n"
		}
		if m.versionsErr != nil {
			return stoppedStyle.Render("  "+m.versionsErr.Error()) + "\n" + helpStyle.Render("r: retry | /: region | "+helpSwitchTab+" | q: quit")
		}
		return m.versions.render(m.width)
	default:
		return m.list.renderBody(m.width)
	}
}

func (m Model) toggleListTab() (tea.Model, tea.Cmd) {
	switch m.listTab {
	case tabClusters:
		m.listTab = tabReleases
		if len(m.releases.items) > 0 {
			_ = writeLastSeenRelease(m.releases.items[0].TagName)
			m.hasNewReleases = false
		}
		if len(m.releases.items) == 0 && !m.releasesLoading {
			m.releasesLoading = true
			return m, m.loadReleases()
		}
	case tabReleases:
		m.listTab = tabAvailableVersions
		m.openVersionsRegionPicker()
		loc, sub := m.versionsQueryContext()
		if loc != "" && sub != "" && m.versions.data.locationKey != loc && !m.versionsLoading {
			m.versionsLoading = true
			m.versionsErr = nil
			return m, m.loadRegionVersions(sub, loc)
		}
	default:
		m.regionPicker.close()
		m.listTab = tabClusters
	}
	return m, nil
}

func (m *Model) openVersionsRegionPicker() {
	m.regionPicker.begin(m.versionsLocation, m.regionPickerCandidates())
}

func (m Model) versionsQueryContext() (location, subscriptionID string) {
	if m.versionsLocation != "" {
		sub := m.versionsSub
		if sub == "" {
			sub = m.selectedSub
		}
		return m.versionsLocation, sub
	}
	return "", m.selectedSub
}

func (m Model) loadRegionVersions(subscriptionID, location string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx := context.Background()
		catalog, err := client.GetRegionKubernetesVersions(ctx, subscriptionID, location)
		if err != nil {
			return versionsLoadedMsg{err: err}
		}
		return versionsLoadedMsg{data: versionTabData{
			locationKey: location,
			catalog:     catalog,
		}}
	}
}

func (m Model) loadClusterOperationLogs() tea.Cmd {
	if m.detail == nil {
		return nil
	}
	c := m.detail.cluster
	client := m.client
	return func() tea.Msg {
		ctx := context.Background()
		entries, err := client.ListClusterOperationLogs(ctx, c.SubscriptionID, c.ResourceGroup, c.Name, c.ResourceID, azure.DefaultActivityLogQueryDays)
		return operationsLoadedMsg{entries: entries, err: err}
	}
}

func (m Model) loadClusterDetail(c azure.Cluster) tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		sub := azure.Subscription{ID: c.SubscriptionID, Name: c.SubscriptionName}
		cluster, err := m.client.GetCluster(ctx, sub, c.ResourceGroup, c.Name)
		if err != nil {
			return clusterDetailErrMsg{err: err}
		}
		return clusterDetailLoadedMsg{cluster: cluster}
	}
}

func (m Model) loadReleases() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		items, err := releases.FetchCalendarReleases(ctx)
		return releasesLoadedMsg{items: items, err: err}
	}
}

func (m Model) loadSubscriptions() tea.Msg {
	ctx := context.Background()

	subs, err := m.client.ListSubscriptions(ctx)
	if err != nil {
		return errMsg{err: err}
	}

	userInfo := m.client.GetUserInfo(ctx)

	return subsLoadedMsg{subs: subs, userInfo: userInfo}
}

func (m Model) loadSelectedClusters() tea.Msg {
	ctx := context.Background()

	var targetSubs []azure.Subscription
	for _, sub := range m.subscriptions {
		if sub.ID == m.selectedSub {
			targetSubs = append(targetSubs, sub)
			break
		}
	}
	if len(targetSubs) == 0 {
		return errMsg{err: fmt.Errorf("no subscription selected")}
	}

	clusters, err := m.client.ListClusters(ctx, targetSubs)
	if err != nil {
		return errMsg{err: err}
	}

	return clustersLoadedMsg{clusters: clusters}
}

var ansiRegex = regexp.MustCompile(`\x1b\[[0-9;]*[a-zA-Z]`)

// countVisualLines counts how many visual lines a string occupies,
// accounting for line wrapping at the given terminal width.
func countVisualLines(s string, width int) int {
	if width <= 0 {
		width = 120
	}
	lines := strings.Split(s, "\n")
	total := 0
	for _, line := range lines {
		stripped := ansiRegex.ReplaceAllString(line, "")
		runeLen := len([]rune(stripped))
		if runeLen == 0 {
			total++
		} else {
			total += (runeLen + width - 1) / width
		}
	}
	return total
}

// fitToHeight truncates each line to terminal width and keeps only
// enough lines to fit within the terminal height.
func fitToHeight(s string, width, height int) string {
	if height <= 0 {
		return s
	}
	if width <= 0 {
		width = 120
	}

	rawLines := strings.Split(s, "\n")
	var result []string
	visualCount := 0

	for _, line := range rawLines {
		// Strip ANSI to measure visible length
		stripped := ansiRegex.ReplaceAllString(line, "")
		runeLen := len([]rune(stripped))

		// How many visual lines this would take
		vLines := 1
		if runeLen > width {
			vLines = (runeLen + width - 1) / width
		}

		if visualCount+vLines > height {
			// Only add if we have room for at least 1 line
			if visualCount < height {
				result = append(result, line)
			}
			break
		}
		result = append(result, line)
		visualCount += vLines
	}

	return strings.Join(result, "\n")
}
