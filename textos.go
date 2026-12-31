package main

import "strings"

// Telas conhecidas em portugues. O que nao esta aqui aparece no texto original.
var perguntas = []struct{ contem, pt string }{
	{"Choose one of the following tasks", "O que você quer fazer?"},
	{"Probing devices", "Procurando discos. Aguarde."},
	{"Please select a disk to continue", "Em qual disco instalar? Tudo que houver nele será apagado."},
	{"Please select one or more disks", "Em qual disco instalar? Tudo que houver nele será apagado."},
	{"Select Virtual Device type", "Como usar os discos? Com um disco só, escolha disco simples."},
	{"Continue with a recommended swap", "Criar a área de troca recomendada, de 8 gigabytes? Ela ajuda quando falta memória."},
	{"The installer detected only", "Esta máquina tem menos memória do que o recomendado, 3 gigabytes. A instalação pode falhar. Continuar mesmo assim?"},
	{"Please select a password", "Crie a senha do administrador, usuário root."},
	{"Please confirm the password", "Repita a senha do administrador."},
	{"passwords did not match", "As senhas não são iguais. A senha não foi trocada."},
	{"is nearly complete", "A cópia terminou. Falta a senha do administrador. Se não trocar, ela continua sendo opnsense, que é conhecida por todos."},
	{"may boot back into the installation media", "A instalação terminou. O que fazer agora? Desligar é o mais seguro: dá tempo de tirar o pendrive."},
	{"An installation error occurred", "Houve um erro na instalação. Tentar continuar mesmo assim?"},
	{"An installation step has been aborted", "Uma etapa foi cancelada. Recomeçar a instalação?"},
	{"No suitable disks found", "Nenhum disco adequado foi encontrado nesta máquina."},
	{"The minimum size", "O disco é pequeno demais. O mínimo é 4 gigabytes."},
	{"not enough disks", "Faltam discos para o tipo escolhido. Escolher de novo?"},
}

var opcoes = map[string]string{
	"Install (ZFS)":    "Instalar com ZFS, recomendado: resiste melhor a quedas de energia",
	"Install (UFS)":    "Instalar com UFS: mais simples, para máquinas com pouca memória",
	"Other Modes >>":   "Outros modos, para especialistas",
	"Import Config":    "Importar configuração de outra instalação",
	"Password Reset":   "Recuperar a senha de uma instalação existente",
	"Force Reboot":     "Reiniciar sem instalar",
	"Force Halt":       "Desligar sem instalar",
	"stripe":           "Disco simples, sem cópia de segurança. Precisa de 1 disco",
	"mirror":           "Espelho: os discos têm a mesma cópia. Precisa de 2 discos",
	"raid10":           "RAID 10. Precisa de 4 discos",
	"raidz1":           "RAID-Z1, aguenta perder 1 disco. Precisa de 3 discos",
	"raidz2":           "RAID-Z2, aguenta perder 2 discos. Precisa de 4 discos",
	"raidz3":           "RAID-Z3, aguenta perder 3 discos. Precisa de 5 discos",
	"Root Password":    "Trocar a senha do administrador",
	"Complete Install": "Concluir a instalação",
	"Reboot now":       "Reiniciar agora",
	"Halt now":         "Desligar agora",
}

func traduzir(s string) string {
	for _, p := range perguntas {
		if strings.Contains(strings.ToLower(strings.ReplaceAll(s, "\n", " ")), strings.ToLower(p.contem)) {
			return p.pt
		}
	}
	return s
}
