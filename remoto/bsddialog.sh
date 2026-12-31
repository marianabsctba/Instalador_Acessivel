#!/bin/sh
# Fica no lugar do bsddialog so durante a instalacao, na memoria do sistema live.
# Em vez de desenhar a tela, grava os argumentos e espera a resposta do PC.
D=/tmp/acessivel
umask 077
for a in "$@"; do
	case "$a" in --print-*|--version) exec /usr/bin/bsddialog "$@" ;; esac
done
n=$(($(cat $D/n) + 1))
tipo=pergunta
for a in "$@"; do
	case "$a" in --mixedgauge|--infobox|--gauge) tipo=aviso ;; esac
done
{
	echo $tipo
	for a in "$@"; do
		printf %s "$a" | b64encode -r x | tr -d '\n'
		echo
	done
} > $D/q.tmp
mv $D/q.tmp $D/q.$n
echo $n > $D/n.tmp && mv $D/n.tmp $D/n
[ $tipo = aviso ] && exit 0
while [ ! -f $D/a.$n ]; do sleep 0.2; done
rc=$(head -n 1 $D/a.$n)
tail -n +2 $D/a.$n >&2
rm -f $D/a.$n
exit $rc
