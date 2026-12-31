package main

import (
	_ "embed"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
)

//go:embed remoto/bsddialog.sh
var shDialogo string

//go:embed remoto/rodar.sh
var shRodar string

//go:embed remoto/discos.sh
var shDiscos string

const dir = "/tmp/acessivel"

var errSenha = errors.New("senha recusada")

// Firewall guarda a conexao SSH e a refaz se ela cair.
type Firewall struct {
	end, senha string
	chave      string // chave do host vista na primeira conexao
	c          *ssh.Client
}

func (f *Firewall) conectar() error {
	cfg := &ssh.ClientConfig{
		User:    "root",
		Auth:    []ssh.AuthMethod{ssh.Password(f.senha)},
		Timeout: 5 * time.Second,
		HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
			v := ssh.FingerprintSHA256(k)
			if f.chave != "" && f.chave != v {
				return errors.New("o firewall do outro lado mudou durante a instalação")
			}
			f.chave = v
			return nil
		},
	}
	n, err := net.DialTimeout("tcp", f.end, 5*time.Second)
	if err != nil {
		return err
	}
	n.SetDeadline(time.Now().Add(20 * time.Second))
	cc, ch, rq, err := ssh.NewClientConn(n, f.end, cfg)
	if err != nil {
		n.Close()
		if strings.Contains(err.Error(), "unable to authenticate") {
			return errSenha
		}
		return err
	}
	n.SetDeadline(time.Time{})
	f.c = ssh.NewClient(cc, ch, rq)
	return nil
}

// emSh embrulha o comando: o shell do root no OPNsense e csh, que nao aceita
// sintaxe de sh nem quebra de linha entre aspas.
func emSh(cmd string) string {
	cmd = strings.ReplaceAll(cmd, "\n", " ")
	return "sh -c '" + strings.ReplaceAll(cmd, "'", `'\''`) + "'"
}

// executar roda um comando; entrada vai pela entrada padrao, nunca na linha de comando.
func (f *Firewall) executar(cmd, entrada string) (string, error) {
	if f.c == nil {
		return "", errors.New("sem conexão")
	}
	type r struct {
		s string
		e error
	}
	ch := make(chan r, 1)
	go func() {
		s, err := f.c.NewSession()
		if err != nil {
			ch <- r{"", err}
			return
		}
		defer s.Close()
		s.Stdin = strings.NewReader(entrada)
		b, err := s.Output(emSh(cmd))
		ch <- r{string(b), err}
	}()
	select {
	case x := <-ch:
		return x.s, x.e
	case <-time.After(60 * time.Second):
		f.c.Close()
		return "", errors.New("o firewall parou de responder")
	}
}

// firme repete o comando refazendo a conexao. So para comandos que podem repetir sem dano.
func (f *Firewall) firme(cmd, entrada string) (string, error) {
	var ult error
	for i := 0; i < 24; i++ {
		s, err := f.executar(cmd, entrada)
		var saiu *ssh.ExitError
		if err == nil || errors.As(err, &saiu) {
			if i > 0 {
				dizer("Conexão recuperada.")
			}
			return s, err
		}
		if i == 0 {
			dizer("A conexão caiu. A instalação continua no firewall. Tentando reconectar.")
		}
		ult = err
		if f.c != nil {
			f.c.Close()
			f.c = nil
		}
		time.Sleep(3 * time.Second)
		if err = f.conectar(); err != nil {
			ult = err
		}
	}
	return "", ult
}

func (f *Firewall) gravar(nome, conteudo string) error {
	_, err := f.firme("umask 077; cat > "+dir+"/"+nome+".tmp && mv "+dir+"/"+nome+".tmp "+dir+"/"+nome, conteudo)
	return err
}

// Disco e um disco da maquina do firewall.
type Disco struct {
	Nome, Modelo, Serie string
	Bytes               int64
	Midia               bool
}

func (d Disco) String() string {
	m := d.Modelo
	if m == "" {
		m = "modelo desconhecido"
	}
	s := fmt.Sprintf("%s, %d gigabytes, %s", d.Nome, (d.Bytes+500_000_000)/1_000_000_000, m)
	if d.Serie != "" && d.Serie != "(null)" {
		s += ", série " + d.Serie
	}
	return s
}

func lerDiscos(s string) map[string]Disco {
	r := map[string]Disco{}
	for _, l := range strings.Split(s, "\n") {
		c := strings.Split(strings.TrimSpace(l), "|")
		if len(c) != 5 || c[1] == "" {
			continue
		}
		b, _ := strconv.ParseInt(c[1], 10, 64)
		r[c[0]] = Disco{c[0], strings.Trim(c[2], "<> "), c[3], b, c[4] == "1"}
	}
	return r
}
