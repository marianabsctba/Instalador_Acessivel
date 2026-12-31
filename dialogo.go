package main

import (
	"encoding/base64"
	"fmt"
	"regexp"
	"strings"
)

// Item e uma opcao de menu ou de lista.
type Item struct {
	Tag, Desc string
	Marcado   bool
}

// Dialogo e uma tela do instalador oficial, ja interpretada.
type Dialogo struct {
	Tipo, Titulo, Texto, Padrao      string
	Sim, Nao, OK, Cancelar           string
	PadraoNao, SemCancelar, Separado bool
	Itens                            []Item
	Resto                            []string
}

var comValor = map[string]bool{
	"--backtitle": true, "--title": true, "--ok-label": true, "--cancel-label": true,
	"--yes-label": true, "--no-label": true, "--default-item": true, "--default-button": true,
	"--hline": true, "--exit-label": true, "--extra-label": true, "--help-label": true,
	"--output-fd": true, "--output-separator": true, "--begin-x": true, "--begin-y": true,
	"--hfile": true, "--theme": true, "--max-input": true, "--sleep": true, "--text-escape": false,
}

var tipos = map[string]bool{
	"--menu": true, "--checklist": true, "--radiolist": true, "--yesno": true, "--msgbox": true,
	"--textbox": true, "--passwordbox": true, "--inputbox": true, "--mixedgauge": true,
	"--infobox": true, "--gauge": true,
}

var cores = regexp.MustCompile(`\\Z.`)
var brancos = regexp.MustCompile(`[ \t]+`)

func limpar(s string) string {
	s = strings.ReplaceAll(cores.ReplaceAllString(s, ""), `\n`, "\n")
	var l []string
	for _, x := range strings.Split(s, "\n") {
		if x = strings.TrimSpace(brancos.ReplaceAllString(x, " ")); x != "" {
			l = append(l, x)
		}
	}
	return strings.Join(l, "\n")
}

// decodificar le o que o bsddialog.sh gravou.
func decodificar(s string) ([]string, error) {
	linhas := strings.Split(strings.TrimSuffix(s, "\n"), "\n")
	var args []string
	for _, l := range linhas[1:] {
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(l))
		if err != nil {
			return nil, err
		}
		args = append(args, string(b))
	}
	return args, nil
}

func interpretar(args []string) (*Dialogo, error) {
	d := &Dialogo{}
	ajuda := false
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--" && d.Tipo != "":
			pos = append(pos, args[i+1:]...)
			i = len(args)
		case tipos[a] && d.Tipo == "":
			d.Tipo = a[2:]
		case comValor[a]:
			if i+1 >= len(args) {
				return nil, fmt.Errorf("falta o valor de %s", a)
			}
			i++
			switch a {
			case "--title":
				d.Titulo = limpar(args[i])
			case "--ok-label":
				d.OK = args[i]
			case "--cancel-label":
				d.Cancelar = args[i]
			case "--yes-label":
				d.Sim = args[i]
			case "--no-label":
				d.Nao = args[i]
			case "--default-item":
				d.Padrao = args[i]
			case "--default-button":
				d.PadraoNao = strings.EqualFold(args[i], "no") || strings.EqualFold(args[i], "cancel")
			}
		case a == "--defaultno" || a == "--default-no":
			d.PadraoNao = true
		case a == "--no-cancel" || a == "--nocancel":
			d.SemCancelar = true
		case a == "--separate-output":
			d.Separado = true
		case a == "--item-help":
			ajuda = true
		case strings.HasPrefix(a, "--"):
		default:
			pos = append(pos, a)
		}
	}
	if d.Tipo == "" {
		return nil, fmt.Errorf("tela sem tipo conhecido: %q", args)
	}
	if len(pos) == 0 {
		return nil, fmt.Errorf("tela sem texto: %q", args)
	}
	d.Texto = limpar(pos[0])
	fixos := map[string]int{"menu": 4, "checklist": 4, "radiolist": 4}[d.Tipo]
	if fixos == 0 {
		if len(pos) > 3 {
			d.Resto = pos[3:]
		}
		return d, nil
	}
	passo := 2
	if d.Tipo != "menu" {
		passo = 3
	}
	if ajuda {
		passo++
	}
	if len(pos) < fixos || (len(pos)-fixos)%passo != 0 {
		return nil, fmt.Errorf("menu com itens incompletos: %q", args)
	}
	for r := pos[fixos:]; len(r) > 0; r = r[passo:] {
		it := Item{Tag: r[0], Desc: limpar(r[1])}
		if d.Tipo != "menu" {
			it.Marcado = strings.EqualFold(r[2], "on")
		}
		d.Itens = append(d.Itens, it)
	}
	return d, nil
}
