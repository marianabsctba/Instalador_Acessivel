#!/bin/bash
# vm.sh live|disk  - so SSH em 127.0.0.1:2222; sem monitor
set -eu
L=$HOME/opnsense-lab; cd $L; mkdir -p run
[ -f run/qemu.pid ] && kill -0 $(cat run/qemu.pid) 2>/dev/null && { echo "ja rodando"; exit 1; }
D=${DISKIMG:-run/alvo.qcow2}; [ -f $D ] || qemu-img create -q -f qcow2 $D 20G
A=(-enable-kvm -cpu host -smp 4 -m 4096 -display none -monitor unix:run/mon.sock,server,nowait -serial file:run/serial.log
 -device ahci,id=ahci -drive id=d0,file=$D,if=none,format=qcow2,cache=unsafe -device ide-hd,drive=d0,bus=ahci.0,serial=ALVO0001,bootindex=2
 -netdev user,id=lan,net=192.168.1.0/24,host=192.168.1.2,dhcpstart=192.168.1.50,restrict=on,hostfwd=tcp:127.0.0.1:2222-192.168.1.1:22,hostfwd=tcp:127.0.0.1:8443-192.168.1.1:443 -device e1000,netdev=lan
 -netdev user,id=wan -device e1000,netdev=wan)
if [ $1 = live ]; then
 [ -f run/live.qcow2 ] && rm run/live.qcow2
 qemu-img create -q -f qcow2 -F raw -b $L/img/OPNsense-26.7-vga-amd64.img run/live.qcow2
 A+=(-device usb-ehci -drive id=usb,file=run/live.qcow2,if=none,format=qcow2,cache=unsafe -device usb-storage,drive=usb,removable=on,bootindex=1); fi
exec qemu-system-x86_64 "${A[@]}" -pidfile run/qemu.pid
