// Instalador acessivel: conduz a instalacao oficial do OPNsense por SSH,
// com perguntas em texto simples, uma por vez, para uso com leitor de tela.
package main

import (
	"bufio"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"golang.org/x/term"
)

var teclado = bufio.NewReader(os.Stdin)
var inicio = time.Now()

// dizer escreve linhas inteiras. Nada de cursor, cor ou moldura.
func dizer(f string, a ...any) { fmt.Printf(f+"\n", a...) }
func bip()                     { fmt.Print("\a") }

func sair(cod int, f string, a ...any) {
	bip()
	dizer(f, a...)
	if term.IsTerminal(int(os.Stdin.Fd())) {
		dizer("Aperte Enter para fechar.")
		teclado.ReadString('\n')
	}
	os.Exit(cod)
}

func ler() string {
	s, err := teclado.ReadString('\n')
	if err != nil && s == "" {
		dizer("Entrada encerrada. Nada mais será feito por este programa.")
		os.Exit(3)
	}
	return strings.TrimRight(s, "\r\n")
}

func lerSenha(p string) string {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		dizer("%s", p)
		return ler()
	}
	dizer("%s Por segurança, as teclas não aparecem nem são faladas. Digite e aperte Enter.", p)
	b, err := term.ReadPassword(int(os.Stdin.Fd()))
	if err != nil {
		sair(1, "Não consegui ler a senha: %v", err)
	}
	return string(b)
}

func simNao(p string, padrao bool) bool {
	d := "não"
	if padrao {
		d = "sim"
	}
	for {
		dizer("%s\nDigite sim ou não. Só Enter vale %s.", p, d)
		switch strings.ToLower(strings.TrimSpace(ler())) {
		case "":
			return padrao
		case "s", "sim":
			return true
		case "n", "nao", "não":
			return false
		}
		dizer("Não entendi.")
	}
}

// escolher devolve o indice, ou -1 para cancelar.
func escolher(p string, op []string, padrao int, cancelar string) int {
	for {
		dizer("%s", p)
		for i, o := range op {
			dizer("%d: %s.", i+1, strings.TrimSuffix(o, "."))
		}
		if cancelar != "" {
			dizer("0: %s.", cancelar)
		}
		if padrao >= 0 {
			dizer("Digite o número e Enter. Só Enter vale %d.", padrao+1)
		} else {
			dizer("Digite o número e Enter.")
		}
		s := strings.TrimSpace(ler())
		if s == "" && padrao >= 0 {
			return padrao
		}
		n, err := strconv.Atoi(s)
		if err == nil && n >= 1 && n <= len(op) {
			return n - 1
		}
		if err == nil && n == 0 && cancelar != "" {
			return -1
		}
		dizer("Opção inválida. Repetindo a pergunta.")
	}
}

// Condutor responde as telas do instalador oficial.
type Condutor struct {
	f            *Firewall
	discos       map[string]Disco
	alvo         []string
	faixa        int
	terminou     bool // o instalador oficial chegou na tela final
	desligar     bool
	senhaTrocada bool
	pulouErro    bool
}

func (c *Condutor) nomeDisco(tag string) (Disco, bool) { d, ok := c.discos[tag]; return d, ok }

func ehDisco(d *Dialogo) bool {
	t := strings.ToLower(d.Texto)
	return strings.Contains(t, "select a disk") || strings.Contains(t, "more disks")
}

// responder devolve o codigo de saida e o texto que o bsddialog daria.
func (c *Condutor) responder(d *Dialogo) (int, string) {
	pt := traduzir(d.Texto)
	bip()
	dizer("")
	switch d.Tipo {
	case "menu", "radiolist":
		if ehDisco(d) {
			return c.escolherDisco(d, pt)
		}
		final := strings.Contains(d.Texto, "boot back into the installation media")
		var op []string
		padrao := 0
		for i, it := range d.Itens {
			t, ok := opcoes[it.Tag]
			if !ok {
				t = it.Tag + ", " + it.Desc
			}
			op = append(op, t)
			if it.Tag == d.Padrao || (final && it.Tag == "Halt now") {
				padrao = i
			}
		}
		if final {
			c.terminou = true
		}
		canc := "Cancelar"
		if d.SemCancelar {
			canc = ""
		}
		n := escolher(pt, op, padrao, canc)
		if n < 0 {
			return 1, ""
		}
		tag := d.Itens[n].Tag
		if tag == "Complete Install" && !c.senhaTrocada &&
			!simNao("A senha do administrador ainda é opnsense, conhecida por todos. Concluir sem trocar?", false) {
			return c.responder(d)
		}
		c.desligar = tag == "Halt now" || tag == "Force Halt"
		return 0, tag
	case "checklist":
		if ehDisco(d) {
			return c.escolherDisco(d, pt)
		}
		var saida []string
		dizer("%s", pt)
		for _, it := range d.Itens {
			if simNao("Marcar "+it.Tag+", "+it.Desc+"?", it.Marcado) {
				saida = append(saida, it.Tag)
			}
		}
		return 0, juntar(d, saida)
	case "yesno":
		if strings.Contains(strings.ToLower(d.Texto), "last chance") {
			return c.ultimaChance(d), ""
		}
		if d.Sim != "" && pt == d.Texto {
			pt += "\nSim significa " + d.Sim + ". Não significa " + d.Nao + "."
		}
		// Tela de erro: o padrao seguro e parar.
		erro := strings.Contains(d.Texto, "installation error occurred")
		if simNao(pt, !d.PadraoNao && !erro) {
			c.pulouErro = c.pulouErro || erro
			return 0, ""
		}
		return 1, ""
	case "passwordbox":
		s := lerSenha(pt)
		if s == "" {
			dizer("Senha vazia não é aceita.")
		}
		if strings.Contains(d.Texto, "confirm") {
			c.senhaTrocada = true
		}
		return 0, s
	case "inputbox":
		p := ""
		if len(d.Resto) > 0 {
			p = d.Resto[0]
		}
		dizer("%s", pt)
		if p != "" {
			dizer("Só Enter vale %s.", p)
		}
		if s := ler(); s != "" {
			return 0, s
		}
		return 0, p
	case "textbox":
		s, err := c.f.firme("head -n 15 '"+strings.ReplaceAll(d.Texto, "'", "")+"'", "")
		if err != nil {
			s = "não consegui ler o registro"
		}
		dizer("%s. Últimas linhas do registro, da mais nova para a mais antiga:\n%s", d.Titulo, s)
	default:
		if strings.Contains(d.Texto, "did not match") {
			c.senhaTrocada = false
		}
		dizer("%s", pt)
	}
	dizer("Aperte Enter para continuar.")
	ler()
	return 0, ""
}

func juntar(d *Dialogo, s []string) string {
	if d.Separado {
		return strings.Join(s, "\n")
	}
	return strings.Join(s, " ")
}

func (c *Condutor) escolherDisco(d *Dialogo, pt string) (int, string) {
	var op, tags []string
	for _, it := range d.Itens {
		x, ok := c.nomeDisco(it.Tag)
		if ok && x.Midia {
			dizer("O disco %s é o pendrive do instalador e ficou fora da lista.", it.Tag)
			continue
		}
		t := it.Tag + ", " + it.Desc
		if ok {
			t = x.String()
		}
		op, tags = append(op, t), append(tags, it.Tag)
	}
	if len(op) == 0 {
		dizer("Não há nenhum disco para instalar além do pendrive.")
		return 1, ""
	}
	if d.Tipo == "menu" {
		n := escolher(pt, op, -1, "Cancelar")
		if n < 0 {
			return 1, ""
		}
		c.alvo = []string{tags[n]}
		return 0, tags[n]
	}
	c.alvo = nil
	if len(op) == 1 {
		n := escolher(pt, op, -1, "Cancelar")
		if n < 0 {
			return 1, ""
		}
		c.alvo = tags
	} else {
		dizer("%s\nVou perguntar um disco por vez.", pt)
		for i := range op {
			if simNao("Usar o disco "+op[i]+"?", false) {
				c.alvo = append(c.alvo, tags[i])
			}
		}
	}
	return 0, juntar(d, c.alvo)
}

func (c *Condutor) ultimaChance(d *Dialogo) int {
	// Confere se o instalador oficial vai apagar exatamente o que foi escolhido.
	linhas := strings.Split(d.Texto, "\n")
	achados := strings.Fields(linhas[len(linhas)-1])
	if len(c.alvo) == 0 || strings.Join(achados, " ") != strings.Join(c.alvo, " ") {
		dizer("Parei por segurança: o disco na confirmação não é o que você escolheu. Nada foi apagado. Texto original: %s", d.Texto)
		return 1
	}
	dizer("Última confirmação. Tudo neste disco será apagado e não dá para desfazer:")
	for _, a := range c.alvo {
		if x, ok := c.nomeDisco(a); ok {
			dizer("%s.", x)
		} else {
			dizer("%s.", a)
		}
	}
	dizer("Para apagar e instalar, digite a palavra APAGAR. Qualquer outra resposta cancela.")
	if strings.EqualFold(strings.TrimSpace(ler()), "apagar") {
		dizer("Confirmado. Preparando o disco.")
		return 0
	}
	dizer("Cancelado. Nada foi apagado.")
	return 1
}

func (c *Condutor) progresso(d *Dialogo) {
	if d.Tipo != "mixedgauge" || len(d.Resto) == 0 {
		if d.Tipo == "infobox" {
			dizer("%s", traduzir(d.Texto))
		}
		return
	}
	n, _ := strconv.Atoi(d.Resto[0])
	if n/10 > c.faixa {
		c.faixa = n / 10
		dizer("Instalando: %d por cento.", c.faixa*10)
		if c.faixa == 9 {
			dizer("Os arquivos já foram copiados. A preparação final demora alguns minutos sem mudar a porcentagem. É normal.")
		}
	}
}

func (c *Condutor) conduzir() (int, error) {
	n := 1
	// Se o programa foi reaberto, retoma da pergunta que ficou parada.
	if s, err := c.f.firme("cat "+dir+"/n", ""); err == nil {
		if v, _ := strconv.Atoi(strings.TrimSpace(s)); v > 1 {
			n = v
		}
	}
	ultimo := time.Now()
	for {
		s, err := c.f.firme(fmt.Sprintf("cd %s; i=0; while [ $i -lt 100 ]; do "+
			"if [ -f q.%d ]; then cat q.%d; exit; fi; "+
			"if [ -f fim ]; then echo fim; cat fim; exit; fi; "+
			"sleep 0.1; i=$((i+1)); done; echo nada", dir, n, n), "")
		if err != nil {
			return 0, err
		}
		switch {
		case strings.HasPrefix(s, "nada"):
			if time.Since(ultimo) > 30*time.Second {
				dizer("Ainda trabalhando. Aguarde.")
				ultimo = time.Now()
			}
			continue
		case strings.HasPrefix(s, "fim"):
			v, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(s, "fim")))
			return v, err
		}
		ultimo = time.Now()
		args, err := decodificar(s)
		if err != nil {
			return 0, err
		}
		d, err := interpretar(args)
		if err != nil {
			return 0, err
		}
		if strings.HasPrefix(s, "aviso") {
			c.progresso(d)
		} else {
			rc, saida := c.responder(d)
			if err := c.f.gravar(fmt.Sprintf("a.%d", n), fmt.Sprintf("%d\n%s", rc, saida)); err != nil {
				return 0, err
			}
		}
		n++
	}
}

func main() {
	end := flag.String("endereco", "192.168.1.1:22", "endereço SSH do firewall")
	painel := flag.String("painel", "https://192.168.1.1", "endereço do painel")
	flag.Parse()
	dizer("Instalador acessível do OPNsense, protótipo.")
	dizer("Antes de começar: ligue o firewall pelo pendrive do OPNsense e ligue este computador por cabo na porta LAN dele.")
	dizer("Procurando o firewall em %s. Isso pode levar alguns minutos.", *end)

	f := &Firewall{end: *end, senha: "opnsense"}
	aviso := time.Now()
	for t := time.Now(); ; time.Sleep(2 * time.Second) {
		err := f.conectar()
		if err == nil {
			break
		}
		if errors.Is(err, errSenha) {
			f.senha = lerSenha("O firewall respondeu, mas não aceitou a senha padrão. Qual é a senha do root?")
			continue
		}
		if time.Since(t) > 10*time.Minute {
			sair(1, "O firewall não respondeu em 10 minutos. Confira se ele ligou pelo pendrive e tente o cabo em outra porta de rede dele. Erro: %v", err)
		}
		if time.Since(aviso) > 20*time.Second {
			dizer("Ainda procurando.")
			aviso = time.Now()
		}
	}
	bip()
	dizer("Firewall encontrado.")

	// Sem o usuario installer, e um sistema ja instalado: nao mexer.
	// No pendrive a raiz e somente leitura; no sistema instalado, nao.
	if r, err := f.firme("mount | grep ' on / ' | grep -c read-only; true", ""); err != nil || strings.TrimSpace(r) != "1" {
		sair(1, "Este OPNsense não está rodando pelo pendrive de instalação. Parei sem mudar nada.")
	}
	// O usuario so aparece no fim do boot, depois de o SSH ja responder.
	// O arquivo booting nunca e apagado; o que vale e a trava nele.
	var v string
	var err error
	for i := 0; i < 90; i++ {
		v, err = f.firme("flock -n /var/run/booting true && grep -q ^installer: /etc/passwd && opnsense-version", "")
		if err == nil {
			break
		}
		if i%10 == 0 {
			dizer("Esperando o firewall terminar de ligar.")
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		sair(1, "O firewall não terminou de ligar em 3 minutos. Parei sem mudar nada. Desligue, ligue de novo e tente outra vez.")
	}
	dizer("Versão: %s.", strings.TrimSpace(v))
	s, err := f.firme("sh -s", shDiscos)
	if err != nil {
		sair(1, "Não consegui listar os discos: %v", err)
	}
	c := &Condutor{f: f, discos: lerDiscos(s)}
	midia := false
	for _, d := range c.discos {
		midia = midia || d.Midia
	}
	if !midia {
		dizer("Atenção: não consegui descobrir qual disco é o pendrive do instalador. Confira bem o nome e o tamanho antes de escolher.")
	}

	st, err := f.firme("if [ -f "+dir+"/fim ] || [ ! -d "+dir+" ]; then echo novo; else echo andando; fi", "")
	if err != nil {
		sair(1, "Falha ao consultar o firewall: %v", err)
	}
	if strings.TrimSpace(st) == "novo" {
		if _, err = f.firme("umask 077; rm -rf "+dir+"; mkdir -p "+dir+"/bin && echo 0 > "+dir+"/n", ""); err == nil {
			if err = f.gravar("bin/bsddialog", shDialogo); err == nil {
				if err = f.gravar("rodar.sh", shRodar); err == nil {
					_, err = f.executar("chmod 700 "+dir+"/bin/bsddialog; daemon -f script -q "+dir+"/tela.log sh "+dir+"/rodar.sh", "")
				}
			}
		}
		if err != nil {
			sair(1, "Não consegui iniciar o instalador: %v", err)
		}
	} else {
		dizer("Já existe uma instalação em andamento. Retomando de onde parou.")
	}

	rc, err := c.conduzir()
	if err != nil {
		sair(1, "Parei por causa de um erro: %v. Abra o programa de novo para retomar.", err)
	}
	if !c.terminou {
		sair(2, "O instalador terminou sem instalar. Código %d. O firewall continua ligado pelo pendrive.", rc)
	}
	if rc != 0 && rc != 42 {
		sair(2, "O instalador terminou com erro, código %d.", rc)
	}
	if c.pulouErro {
		dizer("Atenção: a instalação seguiu depois de um erro e pode estar incompleta.")
	}
	dizer("Instalação concluída em %d minutos e %d segundos.", int(time.Since(inicio).Minutes()), int(time.Since(inicio).Seconds())%60)
	if rc == 42 {
		f.executar("nohup sh -c 'sleep 1; halt -p' >/dev/null 2>&1 &", "")
		dizer("O firewall está desligando. Espere um minuto, tire o pendrive e ligue de novo.")
	} else {
		f.executar("nohup sh -c 'sleep 1; reboot' >/dev/null 2>&1 &", "")
		dizer("O firewall está reiniciando. Tire o pendrive agora.")
	}
	f.c.Close()
	c.esperarPainel(*painel)
}

func (c *Condutor) esperarPainel(url string) {
	dizer("Vou avisar quando o painel responder. Pode levar alguns minutos.")
	h := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{
		DisableKeepAlives: true, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}} // certificado proprio, so testa presenca
	aviso := time.Now()
	caiu := false // so vale o painel que sumiu e voltou; outro aparelho poderia estar respondendo
	for t := time.Now(); time.Since(t) < 15*time.Minute; time.Sleep(3 * time.Second) {
		if time.Since(aviso) > time.Minute {
			dizer("Ainda esperando o firewall ligar.")
			aviso = time.Now()
		}
		r, err := h.Get(url)
		if err != nil {
			caiu = true
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 1<<16))
		r.Body.Close()
		if !caiu || r.StatusCode != 200 || !strings.Contains(string(b), "OPNsense") {
			continue
		}
		// Se a senha padrao ainda abre o SSH, ele ligou pelo pendrive de novo.
		vivo := &Firewall{end: c.f.end, senha: "opnsense"}
		if vivo.conectar() == nil {
			_, e := vivo.executar("grep -q ^installer: /etc/passwd", "")
			vivo.c.Close()
			if e == nil {
				sair(2, "O firewall ligou pelo pendrive de novo. Desligue, tire o pendrive e ligue outra vez.")
			}
		}
		sair(0, "Pronto. O OPNsense instalado está funcionando. Painel: %s. Usuário: root. O navegador vai avisar que o certificado não é conhecido; isso é normal na primeira vez.", url)
	}
	sair(2, "Não consegui confirmar o painel em 15 minutos. Confira se o pendrive foi retirado e se o firewall está ligado.")
}
