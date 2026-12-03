#!/bin/bash
HOST=$(hostname)
UP=$(uptime -p | sed 's/^up //')
CPU=$(vmstat 1 2 | tail -1 | awk '{print 100-$15}')
MEM=$(free | awk '/Mem:/ {printf "%.0f", $3/$2*100}')
DISK=$(df / | awk 'NR==2 {print $5}')

if systemctl is-active --quiet nginx; then NGINX="Running"; else NGINX="Stopped"; fi

echo "Server Health Report"
echo "----------------------"
echo "Hostname : $HOST"
echo "Uptime : $UP"
echo "CPU Usage : ${CPU}%"
echo "Memory Usage : ${MEM}%"
echo "Disk Usage : $DISK"
echo
echo "Services"
echo "Nginx : $NGINX"
echo
echo "Top 5 Memory Consuming Processes"
ps -eo comm --sort=-%mem --no-headers | head -5
