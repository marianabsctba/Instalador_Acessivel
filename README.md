# Instalador acessível do OPNsense (protótipo)

Conduz a instalação **oficial** do OPNsense a partir de outro computador, por SSH,
com perguntas em texto simples, uma por vez. Feito para quem usa leitor de tela.
Não é um OPNsense modificado: a imagem e a lógica de instalação são as oficiais.

## Baixar

[Baixar o instalador.exe, versão 0.1.0, para Windows de 64 bits](https://github.com/marianabsctba/Instalador_Acessivel/releases/download/v0.1.0/instalador.exe)

O programa não tem assinatura digital, então o Windows pode avisar que não o
reconhece. Para abrir mesmo assim, escolha "Mais informações" e depois
"Executar assim mesmo".

## Como usar

1. Ligue o firewall pelo pendrive do OPNsense (imagem `vga` ou `serial`).
2. Ligue o computador por cabo na porta LAN do firewall.
3. Abra o `instalador.exe` e responda às perguntas.

**A instalação apaga o disco escolhido.** Antes disso, o programa lê o nome, o
tamanho e o modelo do disco e só continua se a palavra `APAGAR` for digitada.

Se o programa fechar ou o cabo cair, abra de novo: ele retoma de onde parou.

## Como funciona

O instalador oficial desenha todas as telas com o comando `bsddialog`. Durante a
instalação, só na memória do sistema live, outro `bsddialog` entra no lugar: em
vez de desenhar, entrega a pergunta ao computador e devolve a resposta.

- `remoto/`: o que roda no firewall
- `dialogo.go`: interpreta as telas
- `textos.go`: traduções; tela sem tradução aparece no texto original
- `lab/vm.sh`: máquina virtual de teste (WSL com QEMU)

## Limites conhecidos

- Escolher o boot pelo pendrive, na BIOS, acontece antes deste programa.
- Não grava o pendrive.
- O teclado do console fica no padrão americano.
- Ainda não foi testado com leitor de tela nem em máquina física.

## Compilar

    go test ./...
    go build -trimpath -o instalador.exe .

## Licença

BSD de 2 cláusulas, a mesma do OPNsense: veja [LICENSE](LICENSE). As licenças
das bibliotecas usadas estão em [LICENCAS-DE-TERCEIROS.txt](LICENCAS-DE-TERCEIROS.txt).

Projeto independente, sem vínculo com o OPNsense nem com a Deciso.
