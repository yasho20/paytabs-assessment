# Infra / DevOps Assessment: server01

Linux-based infrastructure environment simulating a small production deployment.

| Item | Value |
|---|---|
| OS | Ubuntu Server 26.04 LTS |
| Hostname | server01 |
| Platform | Oracle VirtualBox VM (4 GB RAM, 2 vCPU, 25 GB disk) |
| Network | NAT with port forwarding (host 2222 → 22, host 8080 → 80) |
| Web server | Nginx (host) + Nginx (Docker) |
| Monitoring | Prometheus Node Exporter |

## Requirements coverage

| Brief requirement | Where it is covered |
|---|---|
| 1. Linux server setup and hardening | Section 2 (users, SSH keys, password policy, sudo, root login disabled, UFW) |
| 2. Web application hosting | Section 3 (Nginx, custom hostname, access/error logs, curl validation) |
| 3. Monitoring and alerting | Section 4 (Node Exporter, systemd service monitoring, Prometheus + Grafana bonus) |
| 4. Network and service troubleshooting | Section 5 (problem, investigation, root cause, resolution) |
| 5. Automation | Section 6 and `configs/healthcheck.sh` |
| 6. Infrastructure documentation | This README: architecture (Section 1), install and configuration (Sections 2-4, 7), security controls (Section 8), monitoring (Section 4), troubleshooting notes (Section 9) |
| 7. Docker deployment | Section 7 (image, container, port mapping, logs, restart policy) |

Note: the assessment brief did not specify what the sample website must display, so the page shows the hostname, stack and deployer.

## Repository layout

```
infra-devops/
├── README.md
├── configs/
│   ├── healthcheck.sh
│   ├── server01.local              (Nginx site config)
│   ├── 01-hardening.conf           (SSH hardening)
│   └── prometheus-node-exporter    (Node Exporter arguments)
└── screenshots/
```

---

## 1. Architecture

```
Users
  |
Internet
  |
Host machine (VirtualBox NAT: 2222 → 22, 8080 → 80)
  |
UFW firewall (allow 22, 80, 443 only)
  |
+-----------------------------------------------+
| server01 (Ubuntu 26.04 LTS)                   |
|                                               |
|  Nginx :80  ----> /var/www/server01.local     |
|  Docker Nginx :8080 -> container :80          |
|  SSH :22 (key only, no root login)            |
|  Node Exporter 127.0.0.1:9100 (localhost only)|
|  Prometheus 127.0.0.1:9090 (localhost only)   |
|  Grafana 127.0.0.1:3000 (SSH tunnel only)     |
|  healthcheck.sh                               |
+-----------------------------------------------+
```

---

## 2. Linux Server Setup & Hardening

### Users
```bash
sudo adduser adminuser
sudo adduser appuser
sudo usermod -aG sudo adminuser
id adminuser
id appuser
```
`adminuser` is in the `sudo` group; `appuser` is a standard unprivileged account.

### SSH key authentication
Key pair generated on the client with `ssh-keygen -t ed25519`; the public key was added to `/home/adminuser/.ssh/authorized_keys` (directory mode 700, file mode 600).

### SSH hardening
`/etc/ssh/sshd_config.d/01-hardening.conf`:
```
PermitRootLogin no
PasswordAuthentication no
```
Validated with:
```bash
sudo sshd -t
sudo systemctl restart ssh
sudo sshd -T | grep -E "permitrootlogin|passwordauthentication"
```
Results: key login as `adminuser` succeeds; `root` and password-based logins are rejected with `Permission denied (publickey)`.

### Password policy
```bash
sudo apt install libpam-pwquality -y
# /etc/security/pwquality.conf
minlen = 12
minclass = 3
maxrepeat = 3
sudo chage -M 90 -m 1 -W 7 adminuser
sudo chage -M 90 -m 1 -W 7 appuser
```
Validation: setting a weak password returns `BAD PASSWORD: The password is shorter than 12 characters`. `chage -l` shows a 90-day maximum age.

### Firewall (UFW)
```bash
sudo ufw allow 22/tcp
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw enable
sudo ufw status verbose
```

| Service | Port |
|---|---|
| SSH | 22 |
| HTTP | 80 |
| HTTPS | 443 |

**Evidence**

Users created, `adminuser` in the sudo group:

![Users](screenshots/users.png)

SSH hardening settings active:

![SSH hardening](screenshots/ssh%20hardening.png)

Key-based login works:

![Key login works](screenshots/key%20login%20works.png)

Root login and password login denied:

![Password denied](screenshots/password%20denied.png)

Password policy and expiry:

![Password policy](screenshots/password%20policy.png)

Firewall rules:

![Firewall](screenshots/firewall.png)

---

## 3. Web Application Hosting (Nginx)

```bash
sudo apt install nginx -y
```
Site root: `/var/www/server01.local/index.html`.

Server block `/etc/nginx/sites-available/server01.local` (enabled via symlink in `sites-enabled`, default site removed):
```nginx
server {
    listen 80;
    server_name server01.local;
    root /var/www/server01.local;
    index index.html;
    access_log /var/log/nginx/server01.access.log;
    error_log /var/log/nginx/server01.error.log;
}
```
Custom hostname: `127.0.0.1 server01.local` added to `/etc/hosts`.

Validation:
```bash
sudo nginx -t
curl http://localhost
curl http://server01.local
curl http://10.0.2.15
tail -3 /var/log/nginx/server01.access.log
```
All three requests return the page with HTTP 200 and appear in the access log.

![Nginx site](screenshots/Nginx%20site.png)

---

## 4. Monitoring & Alerting

### Installation and configuration
```bash
sudo apt install prometheus-node-exporter -y
```
`/etc/default/prometheus-node-exporter`:
```
ARGS="--web.listen-address=127.0.0.1:9100 --collector.systemd --collector.systemd.unit-include=(nginx|ssh|rsyslog).service"
```
The exporter listens on localhost only. Port 9100 is not opened in UFW.

### Metrics covered

| Requirement | Metric |
|---|---|
| CPU usage | `node_cpu_seconds_total` |
| Memory usage | `node_memory_MemTotal_bytes`, `node_memory_MemAvailable_bytes` |
| Disk usage / free space | `node_filesystem_size_bytes`, `node_filesystem_avail_bytes` |
| Network utilization | `node_network_receive_bytes_total`, `node_network_transmit_bytes_total` |
| Uptime | `node_boot_time_seconds` |
| Service status | `node_systemd_unit_state{name=~"nginx|ssh|rsyslog.service"}` |

Service check:
```bash
curl -s localhost:9100/metrics | grep -E '^node_systemd_unit_state\{.*(nginx|ssh|rsyslog)\.service.*state="active"'
```
nginx, ssh and rsyslog all report `1` (active).

Exported metrics for CPU, memory, disk (size and free space), network and uptime:

![Exported metrics](screenshots/exported%20metrics.png)

![Node Exporter](screenshots/NODE%20EXPORTER.png)

Initial install and service status (before the exporter was restricted to localhost):

![Node Exporter metrics](screenshots/prometheus%20node%20exporter.png)

### Bonus: Prometheus + Grafana

**Prometheus** (installed from the Ubuntu repository), bound to localhost only:
```bash
sudo apt install prometheus -y
echo 'ARGS="--web.listen-address=127.0.0.1:9090"' | sudo tee /etc/default/prometheus
sudo systemctl restart prometheus
curl -s 'localhost:9090/api/v1/query?query=up'
```
Both targets (`prometheus` on `localhost:9090` and `node` on `localhost:9100`) report `up = 1`.

**Grafana** runs in Docker on the host network, bound to localhost only:
```bash
sudo docker run -d --name grafana --network host --restart unless-stopped \
  -e GF_SERVER_HTTP_ADDR=127.0.0.1 -v grafana-data:/var/lib/grafana grafana/grafana-oss
curl -s localhost:3000/api/health
```
Grafana is reached through an SSH tunnel, so no extra firewall ports are opened:
```bash
ssh -p 2222 -L 3000:127.0.0.1:3000 adminuser@127.0.0.1
# then open http://localhost:3000
```
Prometheus was added as a data source (`http://localhost:9090`) and the Node Exporter Full dashboard (ID 1860) was imported, showing CPU, memory, disk, network and uptime.

Prometheus targets up:

![Prometheus status](screenshots/prometheus%20status.png)

Grafana data source connected:

![Grafana data source](screenshots/grafana%20datasource.png)

Grafana dashboard:

![Grafana dashboard 1](screenshots/grafana%20dashboard%201.png)

![Grafana dashboard 2](screenshots/grafana%20dashboard%202.png)

---

## 5. Network & Service Troubleshooting

**Problem statement:** The business reports that the hosted website is not accessible.

**Investigation performed**

| Step | Command | Finding |
|---|---|---|
| 1 | `ping -c 3 localhost` | Host and network healthy, 0% packet loss |
| 2 | `curl -v http://localhost` | Connection refused on port 80 (IPv4 and IPv6) |
| 3 | `sudo ss -tulpn \| grep ':80'` | Nothing listening on port 80 (only Docker's 8080) |
| 4 | `systemctl status nginx` | Service in failed state, ExecStartPre exited with status 1 |
| 5 | `sudo journalctl -u nginx -n 15` | `unknown directive "roott" in /etc/nginx/sites-enabled/server01.local:4` |
| 6 | `sudo nginx -t` | Config test failed with the same error |

**Root cause:** A typo (`roott` instead of `root`) on line 4 of the Nginx server block. Nginx tests its configuration before starting, so the test failed, the service did not start, and nothing listened on port 80.

**Resolution:** Restored the correct configuration, validated with `sudo nginx -t`, started the service, and confirmed with `systemctl status`, `ss -tulpn` and `curl http://localhost`.

**Prevention:** Run `nginx -t` before every reload or restart; keep config backups.

Site broken (config typo):

![Troubleshooting broken](screenshots/toubleshooting%20broken.png)

Site restored:

![Troubleshooting fixed](screenshots/troubleshooting%20fixed.png)

---

## 6. Automation: `healthcheck.sh`

Located in `configs/healthcheck.sh`. Run with:
```bash
chmod +x healthcheck.sh
./healthcheck.sh
```
Reports hostname, uptime, CPU usage, memory usage, disk usage, Nginx running status, and the top 5 memory-consuming processes. Tested with Nginx running and stopped (`Nginx : Stopped`).

![Healthcheck](screenshots/healthcheck.png)

Nginx stopped:

![Healthcheck, Nginx stopped](screenshots/healthcheck%20stopped.png)

Nginx running again:

![Healthcheck, Nginx running](screenshots/healthcheck%20running.png)

---

## 7. Docker Deployment

```bash
sudo apt install docker.io -y
sudo systemctl enable --now docker
sudo docker run -d --name nginx -p 8080:80 --restart unless-stopped nginx
```

Validation:
```bash
sudo docker images
sudo docker ps
curl http://localhost:8080
sudo docker logs nginx
sudo docker inspect -f '{{.HostConfig.RestartPolicy.Name}}' nginx
```

![Docker](screenshots/docker.png)

| Concept | Explanation |
|---|---|
| **Image** | Read-only template containing Nginx and its dependencies, pulled from Docker Hub |
| **Container** | A running instance of an image, isolated from the host |
| **Port mapping** | `-p 8080:80` forwards host port 8080 to container port 80 (host Nginx already uses 80) |
| **Logs** | `docker logs nginx` shows the container's stdout/stderr, including access logs |
| **Restart policy** | `unless-stopped` restarts the container after crashes or reboots unless it was stopped manually |

---

## 8. Security Controls Summary

- SSH key-only authentication; root login and password login disabled
- Password policy: minimum 12 characters, 3 character classes, 90-day expiry
- Least privilege: only `adminuser` has sudo; `appuser` is unprivileged
- UFW default-deny incoming; only 22, 80, 443 allowed
- Node Exporter, Prometheus and Grafana bound to localhost; Grafana is reached through an SSH tunnel, so ports 9100, 9090 and 3000 are not exposed
- Config validated (`sshd -t`, `nginx -t`) before restarts

## 9. Troubleshooting Notes

- Nginx fails to start: `sudo nginx -t`, then `sudo journalctl -u nginx`
- Locked out of SSH: confirm the key is in `authorized_keys` with correct permissions (700 on `.ssh`, 600 on the file) before disabling password login
- Port conflicts: `sudo ss -tulpn | grep :<port>`
- Metrics missing: `systemctl status prometheus-node-exporter` and `curl localhost:9100/metrics`
