#!/bin/bash

# Ensure the script is run as root
if [ "$EUID" -ne 0 ]; then 
  echo "Please run as root (use sudo)"
  exit 1
fi

echo "--- Installing Kite Broadcaster ---"

# 1. Copy the binary to the standard location
echo "Copying binary to /usr/local/bin..."
cp ./kite-broadcaster /usr/local/bin/
chmod +x /usr/local/bin/kite-broadcaster

# 2. Copy the systemd service file
echo "Copying service file to /etc/systemd/system..."
cp ./kite-broadcaster.service /etc/systemd/system/

# 3. Create a log file with correct permissions
echo "Setting up logs at /var/log/kite-broadcaster.log..."
touch /var/log/kite-broadcaster.log
chmod 644 /var/log/kite-broadcaster.log

# 4. Reload systemd to recognize the new service
echo "Reloading systemd daemon..."
systemctl daemon-reload

# 5. Enable and Start
echo "Enabling and starting kite-broadcaster..."
systemctl enable kite-broadcaster
systemctl restart kite-broadcaster

echo "--- Installation Complete ---"
systemctl status kite-broadcaster --no-pager
