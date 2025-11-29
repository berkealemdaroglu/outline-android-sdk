#!/bin/bash
# VPN loglarını izleme scripti

echo "🔍 VPN loglarını izliyorum..."
echo "📱 Uygulamada Connect butonuna tıklayın..."
echo ""
echo "Logları durdurmak için Ctrl+C basın"
echo ""

# Logları temizle
adb logcat -c

# Tüm logları izle ve filtrele
adb logcat | grep --line-buffered -E "(GoLog|MainActivity|mobilewrapper|StartVpn|SetTunFileDescriptorInt|forwardTunToDevice|forwardDeviceToTun|Error|Exception|Failed|PANIC|TUN|VPN)" | while read line; do
    echo "$line"
done

