#!/bin/bash
# vm.sh live|disk  - sem monitor. Portas em 127.0.0.1: SSH e WEB (confira antes se estao livres)
# RUN separa os arquivos de cada VM
set -eu
L=$HOME/opnsense-lab; cd $L; R=${RUN:-run}; SSH=${SSH:-28022}; WEB=${WEB:-28443}; mkdir -p $R
[ -f $R/qemu.pid ] && kill -0 $(cat $R/qemu.pid) 2>/dev/null && { echo "ja rodando"; exit 1; }
D=${DISKIMG:-$R/alvo.qcow2}; [ -f $D ] || qemu-img create -q -f qcow2 $D 20G
A=(-enable-kvm -cpu host -smp 4 -m ${MEM:-3200} -display none -monitor unix:$R/mon.sock,server,nowait -serial file:$R/serial.log
 -device ahci,id=ahci -drive id=d0,file=$D,if=none,format=qcow2,cache=none -device ide-hd,drive=d0,bus=ahci.0,serial=ALVO0001,bootindex=2
 -netdev user,id=lan,net=192.168.1.0/24,host=192.168.1.2,dhcpstart=192.168.1.50,restrict=on,hostfwd=tcp:127.0.0.1:$SSH-192.168.1.1:22,hostfwd=tcp:127.0.0.1:$WEB-192.168.1.1:443 -device e1000,netdev=lan
 -netdev user,id=wan -device e1000,netdev=wan)
if [ $1 = live ]; then
 [ -f $R/live.qcow2 ] && rm $R/live.qcow2
 qemu-img create -q -f qcow2 -F raw -b $L/img/OPNsense-26.7-vga-amd64.img $R/live.qcow2
 A+=(-device usb-ehci -drive id=usb,file=$R/live.qcow2,if=none,format=qcow2,cache=none -device usb-storage,drive=usb,removable=on,bootindex=1); fi
exec qemu-system-x86_64 "${A[@]}" -pidfile $R/qemu.pid
