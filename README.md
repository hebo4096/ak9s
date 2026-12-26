# AK9S

A k9s-like TUI tool for managing Azure Kubernetes Service (AKS) clusters.

```
    _    _  ___   ____
   / \  | |/ / _ \/ ___|
  / _ \ | ' / (_) \___ \
 / ___ \| . \\__, |___) |  Manage your AKS Clusters
/_/   \_\_|\_\  /_/|____/ 
```

## Features

- List AKS clusters across Azure subscriptions
- View cluster detail with **tabs**: Managed Cluster summary, each **node pool** (VMSS vs Virtual Machines), and **Operation Logs** (AKS async ops + Activity Log)
- List tabs: **Clusters**, **AKS Releases** (GitHub calendar), **Available Versions** (`az aks get-versions` style per Azure region; **Kubernetes Official** and **LTS** tables)
- Browse latest AKS calendar releases from GitHub (tab on the list view)
- Start / Stop / Delete clusters with commands
- Bulk operations (`/stop /bulk`, `/delete /bulk`)
- Tab completion for commands and cluster names
- Auto-refresh every 30 seconds
- Delete confirmation prompt

## Prerequisites

- Go 1.26.0 or later
- Azure CLI (`az login`) or other Azure credentials configured via [DefaultAzureCredential](https://learn.microsoft.com/en-us/azure/developer/go/azure-sdk-authentication)

## Installation

### Prebuilt binaries (GitHub Releases)

Tagged releases publish archives for **linux** (amd64, arm64), **macOS** (Intel and Apple Silicon), and **Windows** (amd64 and ARM64).

1. Open [Releases](https://github.com/hebo4096/ak9s/releases) and download the archive for your OS/architecture (for example `ak9s_v0.1.0_darwin_arm64.tar.gz`).
2. Extract the binary and move it somewhere on your `PATH`.

```sh
# macOS / Linux example (adjust version and archive name)
VERSION=v0.1.0
ARCH="$(uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')"
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
curl -fsSL -o ak9s.tgz "https://github.com/hebo4096/ak9s/releases/download/${VERSION}/ak9s_${VERSION}_${OS}_${ARCH}.tar.gz"
tar -xzf ak9s.tgz
chmod +x ak9s
sudo mv ak9s /usr/local/bin/
```

`checksums.txt` on each release lists SHA-256 hashes for verification.

Maintainers: push a semver tag to `main` to trigger the release workflow (for example `git tag v0.1.0 && git push origin v0.1.0`).

### From source (go install)

```sh
go install github.com/hebo4096/ak9s@latest
```

### Build from source

```sh
git clone https://github.com/hebo4096/ak9s.git
cd ak9s
go build -o ak9s ./main.go
```

### Move to PATH (optional)

```sh
sudo mv ak9s /usr/local/bin/
```

## Usage

```sh
ak9s
```

### Commands

| Command | Description |
|---------|-------------|
| `/help` | Show available commands |
| `/start NAME/RG` | Start a cluster |
| `/stop NAME/RG` | Stop a cluster |
| `/delete NAME/RG` | Delete a cluster (with confirmation) |
| `/stop /bulk` | Stop all clusters |
| `/delete /bulk` | Delete all clusters (with confirmation) |

Multiple targets can be specified: `/start NAME1/RG1 NAME2/RG2`

Use `Tab` on the cluster list to cycle **Clusters → AKS Releases → Available Versions**. **Available Versions** opens a region field immediately—type a prefix (e.g. `east`) and pick a location to load the regional catalog (`az aks get-versions -l`). Press **`/`** anytime on that tab to change region. In cluster detail, `Tab` switches **Managed Cluster**, node pools, and **Failed Operation Logs**. In command mode, `Tab` completes commands. Paste (including multi-line) works in command input when the terminal supports bracketed paste.

## License

MIT
