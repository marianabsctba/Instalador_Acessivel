#!/bin/sh
D=/tmp/acessivel
PATH=$D/bin:$PATH; export PATH
TERM=xterm; export TERM
BSDINSTALL_KEYMAP_DONE=1; export BSDINSTALL_KEYMAP_DONE
stty rows 50 columns 160
bsdinstall opnsense
echo $? > $D/fim.tmp
mv $D/fim.tmp $D/fim
