# Jellyfin Media Server (Production Homelab Stack)

[![Docker Compose](https://img.shields.io/badge/Docker-Compose-2496ED?logo=docker&logoColor=white)](docker-compose.yaml)
[![Jellyfin](https://img.shields.io/badge/Jellyfin-10.9+-00A4DC?logo=jellyfin&logoColor=white)](https://jellyfin.org)
[![Intel QuickSync](https://img.shields.io/badge/Intel-QuickSync%20(QSV)-0071C5?logo=intel&logoColor=white)](https://jellyfin.org/docs/general/administration/hardware-acceleration/intel)
[![VA--API](https://img.shields.io/badge/Linux-VA--API-E95420?logo=ubuntu&logoColor=white)](https://jellyfin.org/docs/general/administration/hardware-acceleration)
[![Nginx Proxy Manager](https://img.shields.io/badge/Reverse%20Proxy-NPM-F15833?logo=nginx&logoColor=white)](https://nginxproxymanager.com)
[![AdGuard Home](https://img.shields.io/badge/Local%20DNS-AdGuard%20Home-68BC71?logo=adguard&logoColor=white)](https://adguard.com/adguard-home.html)

Production-ready Docker Compose deployment for **Jellyfin Media Server** featuring:
- **Zero-Privilege Hardware Transcoding**: Intel QuickSync (QSV) and AMD VA-API GPU acceleration via `/dev/dri` character device passthrough without running as `root` (`user: 1000:1000` + `group_add`).
- **Tiered Storage Architecture**: Fast NVMe SSD cache volume for instant HLS transcoding scratchpads + resilient bulk storage volume for media libraries.
- **Local Split-Horizon DNS**: Private domain resolution (`jellyfin.homelab.lan`) via AdGuard Home / Pi-hole DNS rewrites.
- **Optimized SSL Reverse Proxy**: Nginx Proxy Manager integration with WebSocket sync-play support, asset caching, and disabled proxy buffering for seamless 4K video playback.

---

## Architecture & Traffic Flow

```
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                              PRODUCTION HOMELAB INGRESS FLOW                           │
├────────────────────────────────────────────────────────────────────────────────────────┤
│                                                                                        │
│   1. CLIENT (Smart TV / Phone / Browser)                                               │
│      └─► Queries DNS: "jellyfin.homelab.lan"                                           │
│                                                                                        │
│   2. LOCAL DNS (AdGuard Home / Pi-hole) [Port 53]                                      │
│      └─► DNS Rewrite: "jellyfin.homelab.lan" ──► Resolves to NPM Host IP (e.g. .100)   │
│                                                                                        │
│   3. NGINX PROXY MANAGER (NPM) [Port 443 HTTPS]                                        │
│      ├─► Terminates SSL Certificate (Wildcard Let's Encrypt / Custom Internal CA)      │
│      ├─► Enforces WebSockets (`Upgrade $http_upgrade`) -> SyncPlay & Remote Control    │
│      ├─► Enforces `proxy_buffering off;` -> Eliminates 4K stream buffering stutter     │
│      └─► Forwards to Jellyfin backend: http://192.168.1.150:8096                       │
│                                                                                        │
│   4. JELLYFIN CONTAINER (Docker on Ubuntu Server)                                      │
│      ├─► Runs non-root (`user: 1000:1000`, `group_add: [109, 44]`)                     │
│      ├─► Direct hardware access: `/dev/dri:/dev/dri` (Intel QuickSync / AMD VA-API)    │
│      ├─► /cache ──► NVMe SSD (fast temporary HLS segments)                             │
│      └─► /media ──► HDD array / NAS (movies, tv, music)                                │
│                                                                                        │
└────────────────────────────────────────────────────────────────────────────────────────┘
```

---

## Repository Files

| File | Purpose |
|------|---------|
| [`docker-compose.yaml`](docker-compose.yaml) | Container specification with non-root security context, GPU `/dev/dri` passthrough, and volume bindings. |
| [`.env.example`](.env.example) | Environment variable template (UID/GID mappings, storage paths, domain, and timezone). |
| [`README.md`](README.md) | Full setup, Ubuntu command explanations, DNS/proxy guide, and verification steps. |

---

## Quick Start (TL;DR)

```bash
# 1. Clone or navigate to the directory
cd services/jellyfin

# 2. Create your environment file
cp .env.example .env

# 3. Create required host directories
sudo mkdir -p /mnt/storage/appdata/jellyfin/{config,cache} /mnt/storage/media/{movies,tv}
sudo chown -R 1000:1000 /mnt/storage/appdata/jellyfin /mnt/storage/media

# 4. Start the stack
docker compose up -d

# 5. Check logs
docker compose logs -f jellyfin
```

---

## Ubuntu Server Setup Guide (Command-by-Command)

This section explains **every command** needed to deploy and verify this stack on Ubuntu Server (20.04, 22.04, or 24.04 LTS).

### Step 1: Detect Host GPU & Hardware Acceleration Nodes

Before enabling hardware transcoding, verify that your Linux kernel recognizes your integrated or discrete GPU and has created the Direct Rendering Manager (DRM) device nodes:

```bash
lspci -nn | grep -E "VGA|3D|Display"
```
- **What it does**: Queries the PCI bus (`lspci`) with numeric vendor/device IDs (`-nn`) and filters for graphics controllers.
- **Why it is needed**: Confirms your CPU's integrated GPU (e.g. Intel UHD 730/770, Iris Xe, N100) or discrete GPU (Intel Arc, AMD Radeon) is active in the BIOS/UEFI.
- **Example output**:
  ```text
  00:02.0 VGA compatible controller [0300]: Intel Corporation Alder Lake-N [UHD Graphics] [8086:46d1]
  ```

Next, verify that the Linux kernel DRM character devices exist:

```bash
ls -l /dev/dri
```
- **What it does**: Lists character device files in `/dev/dri`.
- **Why it is needed**: Hardware acceleration requires two device nodes:
  - `card0`: The primary DRM card node.
  - `renderD128`: The render node dedicated to headless compute and hardware video decode/encode (VA-API / Intel QuickSync).
- **Example output**:
  ```text
  total 0
  crw-rw----+ 1 root video  226,   0 Nov 12 10:00 card0
  crw-rw----+ 1 root render 226, 128 Nov 12 10:00 renderD128
  ```

---

### Step 2: Determine Host Group IDs (GID) for GPU Access

By default, `/dev/dri/renderD128` is owned by the `render` group, and `/dev/dri/card0` is owned by the `video` group. To allow our non-root container user (`1000:1000`) to access the GPU without running as `root` (UID 0), we must determine their numeric GIDs on Ubuntu:

```bash
getent group render | cut -d: -f3
```
- **What it does**: Looks up the `render` entry in `/etc/group` and extracts the 3rd field (the numeric GID).
- **Why it is needed**: On Ubuntu 22.04/24.04, `render` is typically `109` or `110`. We place this value in `.env` as `RENDER_GID`.

```bash
getent group video | cut -d: -f3
```
- **What it does**: Looks up the `video` entry in `/etc/group` and extracts the numeric GID.
- **Why it is needed**: On Ubuntu/Debian, `video` is typically `44`. We place this value in `.env` as `VIDEO_GID`.

```bash
id -u && id -g
```
- **What it does**: Prints the UID and GID of your current Ubuntu shell user.
- **Why it is needed**: Typically returns `1000` and `1000`, matching `PUID` and `PGID` in `.env`.

> [!IMPORTANT]
> **Why `group_add` is used instead of `--privileged`**:
> Running Docker containers in `privileged` mode gives the container full root access to the host kernel and all devices, creating a serious security vulnerability. Specifying `group_add: ["109", "44"]` grants the non-root container process precise permissions to read/write `/dev/dri/renderD128` without granting any extra host privileges.

---

### Step 3: Install Driver & Monitoring Packages on Ubuntu Host

Install the necessary user-space VA-API drivers and CLI monitoring tools:

#### For Intel QuickSync (Intel Core 6th–14th Gen, N100, Intel Arc):
```bash
sudo apt update && sudo apt install -y intel-media-va-driver-non-free vainfo intel-gpu-tools
```
- **`intel-media-va-driver-non-free`**: The official Intel iHD VA-API driver providing complete hardware decode and encode support for H.264, HEVC (8-bit and 10-bit), VP9, and AV1.
- **`vainfo`**: Diagnoses and displays all supported VA-API profiles and entrypoints on the host.
- **`intel-gpu-tools`**: Provides `intel_gpu_top`, a real-time monitor showing GPU render and video engine loads.

#### For AMD APUs / GPUs:
```bash
sudo apt update && sudo apt install -y mesa-va-drivers vainfo radeontop
```

Verify host VA-API driver initialization:
```bash
vainfo
```
- **Expected output**: Shows `Driver version: Intel iHD driver for Intel(R) Gen Graphics` and a list of supported profiles ending with `VAEntrypointVLD` (hardware decoding) and `VAEntrypointEncSlice` (hardware encoding).

---

### Step 4: Create Host Storage Directories & Configure Permissions

Create the persistent application data directory and the media storage structure:

```bash
sudo mkdir -p /mnt/storage/appdata/jellyfin/config \
              /mnt/storage/appdata/jellyfin/cache \
              /mnt/storage/media/movies \
              /mnt/storage/media/tv
```
- **`/mnt/storage/appdata/jellyfin/config`**: Stores Jellyfin's SQLite database, server settings, user profiles, and image metadata.
- **`/mnt/storage/appdata/jellyfin/cache`**: **Crucial optimization!** During transcoding, Jellyfin writes hundreds of temporary HLS video segments (`.ts` files). Placing this on a fast NVMe SSD prevents disk I/O bottlenecks and stuttering.
- **`/mnt/storage/media`**: Your media library. Can reside on a larger HDD array, ZFS pool, or mounted NFS/SMB share.

Set ownership so the container user (`1000:1000`) has full read/write access:

```bash
sudo chown -R 1000:1000 /mnt/storage/appdata/jellyfin /mnt/storage/media
sudo chmod -R 775 /mnt/storage/appdata/jellyfin /mnt/storage/media
```
- **Why it is needed**: If the container process cannot write to `/config` or `/cache`, Jellyfin will fail to boot or throw `Access to the path '/cache/transcodes' is denied` errors during video playback.

---

### Step 5: Configure Environment Variables

Copy `.env.example` to `.env`:

```bash
cp .env.example .env
```

Open `.env` in your editor (`nano .env`) and adjust values if your paths or GIDs differ:

```ini
# User & Group IDs (matches host user)
PUID=1000
PGID=1000

# GPU Hardware Acceleration (from getent group render / video)
RENDER_GID=109
VIDEO_GID=44

# Local domain name
DOMAIN=jellyfin.homelab.lan

# Storage locations
DATA_DIR=/mnt/storage/appdata/jellyfin
MEDIA_DIR=/mnt/storage/media

# Timezone
TZ=Asia/Kolkata
```

---

### Step 6: Validate & Launch the Docker Compose Stack

Verify the compose configuration with interpolated environment variables:

```bash
docker compose config
```
- **What it does**: Parses `docker-compose.yaml` + `.env`, validates YAML syntax, and prints the resolved configuration.
- **What to check**: Ensure `group_add` displays your numeric GIDs (e.g. `109` and `44`) and `volumes` show your absolute host paths.

Launch Jellyfin in detached background mode:

```bash
docker compose up -d
```
- **What it does**: Pulls the official `jellyfin/jellyfin:latest` image if not cached, creates container networks and volumes, and starts the container.

Check container status:

```bash
docker compose ps
```
- **Expected output**: State should show `Up` with `0.0.0.0:8096->8096/tcp`.

Inspect startup logs:

```bash
docker compose logs -f jellyfin
```
- **What to look for**: Lines indicating `Kestrel is listening on [http://0.0.0.0:8096]` and `Core startup complete`. Press `Ctrl+C` to exit log streaming.

---

### Step 7: Verify GPU Access Inside the Running Container

Verify that the running container correctly has read/write access to `/dev/dri`:

```bash
docker exec -it jellyfin ls -l /dev/dri
```
- **Expected output**:
  ```text
  crw-rw----+ 1 root video  226,   0 Nov 12 10:00 card0
  crw-rw----+ 1 root render 226, 128 Nov 12 10:00 renderD128
  ```

Run Jellyfin's internal bundled FFmpeg `vainfo` tool to verify the container's GPU driver stack:

```bash
docker exec -it jellyfin /usr/lib/jellyfin-ffmpeg/vainfo
```
- **What it does**: Executes `vainfo` using Jellyfin's custom compiled FFmpeg binary inside the container.
- **Why it is needed**: Proves that Jellyfin's runtime libraries can communicate directly with the host GPU kernel driver via `/dev/dri/renderD128`.

---

### Step 8: Configure Hardware Acceleration in the Jellyfin Web UI

1. Open your browser to `http://<SERVER-IP>:8096` and complete the initial setup wizard (language, initial admin account, and media library paths `/media/movies` and `/media/tv`).
2. Click the top-left hamburger menu ➔ **Administration** ➔ **Dashboard**.
3. Under the **Server** section, click **Playback** ➔ **Transcoding**.
4. Configure the settings:
   - **Hardware acceleration**: Select **Intel QuickSync (QSV)** (for Intel CPUs) or **VAAPI** (for AMD or generic Intel).
   - **VA-API Device / QSV Device**: Set to `/dev/dri/renderD128`.
   - **Enable hardware decoding for**: Check the codecs supported by your CPU (typically **H264**, **HEVC**, **VP9**, and **AV1** on modern chips).
   - **Enable Hardware Encoding**: ✅ Checked.
   - **Enable Intel Low-Power H.264 / HEVC hardware encoder**: ✅ Checked (supported on Intel Gen 9+ / Alder Lake / N100).
   - **Allow subtitle extraction on the fly**: ✅ Checked.
5. Click **Save** at the bottom of the page.

---

## AdGuard Home DNS & Nginx Proxy Manager Setup

To access your Jellyfin server securely over HTTPS at `https://jellyfin.homelab.lan` without entering IP addresses or port numbers:

### Step 9: Configure Local DNS Rewrite in AdGuard Home

In the AdGuard Home Web UI (`http://<ADGUARD-IP>:3000`):
1. Navigate to: **Filters** ➔ **DNS rewrites**.
2. Click **Add DNS rewrite**.
3. Enter:
   - **Domain name:** `jellyfin.homelab.lan` (or wildcard `*.homelab.lan`)
   - **IP address:** `<NPM-HOST-IP>` (e.g. `192.168.1.100` — the host where Nginx Proxy Manager is running).
4. Click **Save**.

Verify DNS resolution from any client computer on your network:

```bash
nslookup jellyfin.homelab.lan <ADGUARD-IP>
```
- **Expected output**: Resolves directly to your NPM IP address.

---

### Step 10: Configure Reverse Proxy in Nginx Proxy Manager (NPM)

In the Nginx Proxy Manager Web UI (`http://<NPM-IP>:81`):
1. Navigate to **Hosts** ➔ **Proxy Hosts** ➔ Click **Add Proxy Host**.

#### Tab 1: Details
- **Domain Names**: `jellyfin.homelab.lan`
- **Scheme**: `http`
- **Forward Hostname / IP**: `<JELLYFIN-HOST-IP>` (e.g. `192.168.1.150` or the Docker container name if sharing a network)
- **Forward Port**: `8096`
- **Toggles**:
  - ✅ **Cache Assets**: `ON` (Caches static JS/CSS, posters, and backdrop artwork)
  - ✅ **Block Common Exploits**: `ON`
  - ✅ **Websockets Support**: `ON` *(CRITICAL: Required for SyncPlay, live playback synchronization, and player remote control)*


#### Tab 3: Advanced (Custom Nginx Configuration for 4K Streaming)
Paste the following into the **Custom Nginx Configuration** block:

```nginx
# ==============================================================================
# Jellyfin Streaming Buffer Optimizations
# ==============================================================================

# Disable buffering for low-latency live streams and instant seeking
proxy_buffering off;
proxy_request_buffering off;
proxy_http_version 1.1;

# Increase client upload limit for subtitle & metadata uploads
client_max_body_size 100M;

# Extend timeouts for long-running transcoded streams
proxy_read_timeout 3600s;
proxy_send_timeout 3600s;
send_timeout 3600s;
```

> [!TIP]
> **Why `proxy_buffering off;` is essential**:
> By default, Nginx attempts to buffer incoming backend responses to temporary disk files before sending them to the client. During 4K high-bitrate media playback (50–100 Mbps), proxy buffering causes high disk I/O thrashing on the reverse proxy and triggers frequent buffering pauses on Smart TVs and mobile clients. Disabling buffering streams video chunks directly from Jellyfin to the client with sub-second latency.

---

## Hardware Transcoding Verification

To confirm that GPU hardware transcoding is actively functioning:

1. Open `https://jellyfin.homelab.lan` on a browser or phone.
2. Start playing a high-bitrate 4K or 1080p video.
3. Open playback settings (gear icon ⚙️) and manually lower the resolution to force a transcode (e.g. select `720p - 2.0 Mbps`).
4. Click the gear icon ⚙️ ➔ **Playback Info**.
   - Check the **Transcoding Info** section.
   - It should state:
     - `Transcode reason: Container bitrate exceeds limit`
     - `Video codec: H264 (Direct)` or `HEVC -> H264`
     - `Hardware encoding: Intel QuickSync` (or `VA-API`)

5. On your Ubuntu host terminal, run:

```bash
sudo intel_gpu_top
```
- **What to look for**: The `Video` and `VideoEnhance` engine bars will illuminate to 25%–60% utilization while your host CPU usage remains under 5%!

---

## Troubleshooting & Common Gotchas (Ubuntu)

### 1. `Failed to initialise VAAPI connection: -1`
- **Cause**: The container user does not have permission to open `/dev/dri/renderD128`.
- **Fix**: Check host GID with `getent group render | cut -d: -f3`. If it is `110` instead of `109`, update `RENDER_GID=110` in `.env` and restart:
  ```bash
  docker compose down && docker compose up -d
  ```

### 2. `Access to the path '/cache/transcodes' is denied`
- **Cause**: The `/mnt/storage/appdata/jellyfin/cache` folder has root ownership.
- **Fix**: Re-apply ownership on the host:
  ```bash
  sudo chown -R 1000:1000 /mnt/storage/appdata/jellyfin
  ```

### 3. Subtitle Transcoding Stutter
- **Cause**: Complex ASS/SSA styled anime subtitles force Jellyfin to burn subtitles into video frames using CPU rasterization.
- **Fix**: In Jellyfin user settings ➔ **Subtitles**, set **Burn Subtitles** to **Only complex formats** or **Drop-down** to ensure SRT subtitles render client-side.

### 4. Transcode Cache Filling Root Drive
- **Cause**: Default transcode path placed on small OS partition.
- **Fix**: Ensure `DATA_DIR` in `.env` points to a mount point with ample free space (at least 50GB recommended for multiple concurrent 4K transcodes).

---

## Maintenance & Operations

### View Live Logs
```bash
docker compose logs -f --tail=100 jellyfin
```

### Update to Latest Version
```bash
docker compose pull
docker compose up -d
docker image prune -f
```

### Stop Service
```bash
docker compose down
```
