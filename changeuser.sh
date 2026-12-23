DEPLOY_USER="hikuga"

sudo mkdir -p /var/www/sewerp/backend/storage_data /var/www/sewerp/backend/backups /var/www/sewerp/frontend
sudo chown -R "${DEPLOY_USER}:www-data" /var/www/sewerp
sudo chmod 2755 /var/www/sewerp /var/www/sewerp/backend /var/www/sewerp/frontend

sudo tee /etc/systemd/system/sewerp-backend.service >/dev/null <<EOF
[Unit]
Description=SewERP Backend API (Go)
After=network-online.target postgresql.service
Wants=network-online.target

[Service]
Type=simple
User=${DEPLOY_USER}
Group=www-data
WorkingDirectory=/var/www/sewerp/backend
ExecStart=/bin/bash -c 'set -a && . /home/${DEPLOY_USER}/.sewerp.env && set +a && exec /var/www/sewerp/backend/sewerp-app'
Environment=GOMEMLIMIT=200MiB
Restart=always
RestartSec=3
KillMode=mixed
TimeoutStopSec=15
MemoryMax=256M
NoNewPrivileges=true
PrivateTmp=true
StandardOutput=journal
StandardError=journal
SyslogIdentifier=sewerp-backend

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl daemon-reload
sudo systemctl enable sewerp-backend

SYSCTL="$(command -v systemctl)"
echo "${DEPLOY_USER} ALL=(root) NOPASSWD: ${SYSCTL} restart sewerp-backend, ${SYSCTL} is-active sewerp-backend, ${SYSCTL} status sewerp-backend --no-pager" | sudo tee /etc/sudoers.d/sewerp-deploy >/dev/null
sudo chmod 440 /etc/sudoers.d/sewerp-deploy
sudo visudo -c