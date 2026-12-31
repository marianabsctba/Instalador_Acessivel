package main

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestMenu(t *testing.T) {
	d, err := interpretar([]string{"--backtitle", "OPNsense Installer", "--title", "OPNsense 26.7", "--cancel-label", "Exit",
		"--menu", "Choose one.", "0", "0", "0", "Install (ZFS)", "ZFS GPT", "Install (UFS)", "UFS GPT"})
	if err != nil || d.Tipo != "menu" || len(d.Itens) != 2 || d.Itens[1].Tag != "Install (UFS)" || d.Cancelar != "Exit" {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestMenuComAjuda(t *testing.T) {
	d, err := interpretar([]string{"--item-help", "--default-item", "stripe", "--menu", "x", "1", "2", "3", "stripe", "d", "h", "mirror", "d", "h"})
	if err != nil || len(d.Itens) != 2 || d.Padrao != "stripe" {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestLista(t *testing.T) {
	d, err := interpretar([]string{"--separate-output", "--checklist", "x", "1", "2", "3", "ada0", "Disco", "off", "ada1", "", "on"})
	if err != nil || !d.Separado || d.Itens[0].Marcado || !d.Itens[1].Marcado {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestUltimaChance(t *testing.T) {
	d, err := interpretar([]string{"--default-button", "no", "--yesno", `Last Chance! \Z1Sure\Zn?\n\n    ada0\n\n`, "0", "0"})
	if err != nil || !d.PadraoNao || d.Texto != "Last Chance! Sure?\nada0" {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestProgresso(t *testing.T) {
	d, err := interpretar([]string{"--title", "p", "--mixedgauge", "", "0", "0", "42", "--", "Cloning", "50"})
	if err != nil || d.Tipo != "mixedgauge" || d.Resto[0] != "42" {
		t.Fatalf("%+v %v", d, err)
	}
}

func TestItensIncompletos(t *testing.T) {
	if _, err := interpretar([]string{"--menu", "x", "0", "0", "0", "so-tag"}); err == nil {
		t.Fatal("devia recusar")
	}
}

func TestEmSh(t *testing.T) {
	if s := emSh("echo 'a b';\necho c"); s != `sh -c 'echo '\''a b'\''; echo c'` {
		t.Fatal(s)
	}
}

func TestDecodificar(t *testing.T) {
	e := func(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }
	a, err := decodificar("pergunta\n" + e("--yesno") + "\n\n" + e("0 com espaço") + "\n")
	if err != nil || strings.Join(a, "|") != "--yesno||0 com espaço" {
		t.Fatalf("%q %v", a, err)
	}
}
