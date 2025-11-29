#!/bin/bash
# Android uygulama loglarını izleme scripti

echo "🔍 Outline VPN loglarını izliyorum..."
echo "📱 Uygulamada Connect butonuna tıklayın..."
echo ""
echo "Logları durdurmak için Ctrl+C basın"
echo ""

adb logcat -c
adb logcat | grep -E "(MainActivity|StartVpn|mobilewrapper|Error|Exception|Failed|PANIC|State)"

