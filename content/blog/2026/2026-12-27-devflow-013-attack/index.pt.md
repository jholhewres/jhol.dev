---
title: "Ataquei o Meu Próprio Site: o devflow 0.13 e o Que Mudou Desde Novembro"
date: 2026-12-27
tags: ["ai", "devflow", "security", "pentest", "red-team", "code-review"]
summary: "Rodei o ataque do devflow 0.13 neste site. Ele confirmou 9 falhas, eu corrigi, e quando ataquei a correção apareceram outras. Neste post eu mostro a saída dos testes e conto o estudo, a spec e as medições que levaram até essa versão."
image: devflow-013-attack.jpg
reading_time: 9
---

No [post de novembro](/blog/devflow-attack) eu contei por que coloquei um agente pra atacar o meu código em vez de só revisar. Terminei dizendo que a revisão me diz onde olhar e o ataque me diz se é verdade.

Faltava uma parte: dá pra confiar no "é verdade" do ataque? Um teste pode falhar por outro motivo, e uma correção pode fechar só o caso que o exploit testou. Da versão 0.8 até a 0.13, foi nisso que eu mais trabalhei. O sandbox sem rede já existia. O que mudou foi o quanto eu acredito no que sai dele.

E eu ainda não tinha feito o teste mais óbvio, que era apontar o ataque pra este site.

![Os mesmos testes de ataque antes e depois da correção, com os controles](devflow-013-attack.pt.webp)

## Red, Blue e Purple

Esses nomes vêm da segurança tradicional. O [NIST](https://csrc.nist.gov/glossary/term/red_team_blue_team_approach) define o red team como um grupo autorizado a imitar um atacante, e o blue team como o grupo que defende. Purple é o nome que se dá quando os dois [trabalham juntos e trocam o que descobriram](https://rapid7.com/fundamentals/what-is-a-purple-team).

Usei essa divisão pra organizar o devflow:

- **red:** o atacante, que escreve o exploit e roda no sandbox;
- **blue:** o defensor, que recebe a falha confirmada e escreve um patch pra eu ler. Ele nunca aplica sozinho;
- **purple:** as lições, que guardam o que foi provado. Por padrão elas só ficam guardadas, e repassar pra próxima rodada é opcional.

É uma analogia. Um red team de verdade também testa pessoas, processos e se alguém percebe o ataque. O devflow só olha código.

## O Estudo e a Spec

Antes de escrever a 0.9 eu parei pra ler como outros projetos resolviam o mesmo problema. O que mais ajudou foi a [skill de auditoria da Cloudflare](https://github.com/cloudflare/security-audit-skill), que é MIT. Parte do texto do devflow e dos casos que eu uso pra medir a revisão vem dela, com crédito no repositório.

Dois trabalhos deste ano ajudam a ver por que vale insistir nisso:

- O [RvB](https://arxiv.org/abs/2601.19726) põe um red team e um blue team de modelos em rodadas, um respondendo ao outro. Os autores relatam 90% de sucesso de defesa ao corrigir código com CVEs conhecidas.
- Um [levantamento de novembro](https://arxiv.org/abs/2611.26601) mostra que o número de vulnerabilidades divulgadas mais que dobrou em 2026, mas o tempo entre o relato e a correção quase não mudou. Achar ficou mais fácil. Corrigir, não.

Do estudo desses projetos saiu uma spec com uma regra que eu não tinha antes: recurso novo só vira padrão se provar ganho, com no máximo 20% a mais de tokens e de tempo e sem bloquear mais mudanças boas por engano.

Em resumo, as versões ficaram assim:

- **0.8:** o exploit precisa dizer com que mensagem vai falhar. O atacante vê o resultado, tenta de novo, procura a mesma causa no resto do código e ataca a própria correção.
- **0.10 e 0.11:** o relatório diz o que não foi olhado, e nada é confirmado sem um teste de controle.
- **0.12:** entram o defensor e as lições.
- **0.13:** corrige um erro que fazia falhas reais ficarem sem prova em Jest, Vitest, pytest, PHPUnit e Pest.

## Os Bloqueios Errados Não Eram Errados

Pra medir a revisão, eu uso mudanças em que a resposta já é conhecida. Quando ela bloqueava uma mudança dada como limpa, eu contava como erro. Várias decisões minhas usaram essa conta.

Só que ninguém tinha lido o que esses bloqueios diziam. Quando cada um foi conferido no código, 17 de 20 eram [falhas reais que o gabarito não tinha](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/measurements/2026-12-what-the-review-blocks.md). Quem conferiu foi um agente meu, não uma segunda pessoa, e isso está escrito na página.

Medi tudo de novo. Nenhum recurso novo passou na regra, então a 0.13 não ligou nenhum por padrão. O defensor é o melhor exemplo: ele fechou a falha nas 14 vezes em que foi chamado (7 casos, duas vezes cada), mas gastou de 34% a 75% mais tokens. Continua desligado, e liga quem quiser.

## O Ataque a Este Site

Este site é um servidor em Go, com código [aberto no GitHub](https://github.com/jholhewres/jhol.dev). Rodei primeiro a revisão e depois o ataque, sempre numa cópia local. Nada foi testado contra o site no ar.

O ataque levou 16 minutos e levantou 16 hipóteses:

- **9 confirmadas**, cada uma com um exploit que rodou no sandbox;
- **5 refutadas** pela leitura do código, que já tinha a proteção. Essas não rodaram;
- **2 não executadas**.

Cada exploit vem com um controle, que é o uso normal da mesma função. No exploit, `FAIL` quer dizer que o ataque funcionou. O controle precisa dar `PASS`, senão o teste só está quebrado. Esta é parte da saída antes da correção:

```text
--- FAIL: TestAttackPageViewOversizedPath
--- PASS: TestAttackPageViewOversizedPathControl
--- FAIL: TestAttackRateLimitSpoofedHeader
--- PASS: TestAttackRateLimitSpoofedHeaderControl
--- FAIL: TestAttackRotationErasesArchive
--- PASS: TestAttackRotationErasesArchiveControl
```

A falha que mais importava estava na contagem de visitas. O site gravava qualquer endereço pedido, existisse ou não, e reescrevia o arquivo inteiro a cada visita. Com 3 mil pedidos na cópia local, a memória foi de 18 para 158 MB e o disco recebeu 341 MB de escrita. Depois da correção, a memória parou em 24 MB e nada foi gravado, porque aqueles endereços não existiam.

Essa a revisão já tinha achado antes. O ataque mostrou que ela se juntava com outra e ficava pior, e provou as duas.

A severidade também pede leitura. O relatório marcou como crítico não haver limite de tentativas na senha do admin, porque a nota parte de um piso por tipo de falha. A senha é longa, então na prática o risco era bem menor. Corrigi do mesmo jeito.

## Quando a Correção Também Foi Atacada

Com tudo corrigido, ataquei a correção. Ela tinha **mais 7 falhas confirmadas**.

Quatro tinham a mesma causa: eu limitava pedidos por endereço, mas em IPv6 uma pessoa costuma ter uma faixa inteira de endereços. O domínio não usa IPv6, e as outras três eram de gravidade baixa ou dependiam de rodar em Docker, que eu não uso aqui. Mas o código é público e alguém pode rodar de outro jeito. Corrigi as sete.

Ataquei mais uma vez e vieram outras 5, todas sem gravidade pro site no ar. Corrigi e parei ali. Sempre dá pra rodar de novo, então eu precisava de um critério: parar quando uma rodada não traz nada sério que alcance o que está publicado.

Dois testes do primeiro ataque continuaram dando `FAIL`, e o motivo não era falha aberta. Um chamava uma função que o site não usa mais. O outro esperava que a visita fosse gravada na hora, e agora ela vai para o disco em até 5 segundos.

Adaptei os dois e pedi pra um agente que não tinha escrito a correção conferir. Ele aprovou um e reprovou o outro: a falha estava fechada, mas o meu teste passaria mesmo se ela voltasse. Escrevi outro, e só aceitei depois de recolocar o problema de três jeitos e ver o teste falhar quando devia.

Um `PASS` sozinho não prova muita coisa. Eu preciso ter visto aquele teste falhar.

## O Modelo Também Decide

Em novembro eu escrevi uma seção chamada "Por Que o Modelo Não Recusa", e dei o crédito ao formato: teste, sandbox e autorização. Hoje eu escreveria diferente. O formato deixa claro o que está sendo pedido, mas quem decide é também a política do fornecedor, e ela mudou bastante. Isto é o que as páginas deles diziam em 27 de dezembro de 2026:

- **Anthropic:** o [Cyber Verification Program](https://support.claude.com/en/articles/14604842-real-time-cyber-safeguards-on-claude) tem três níveis: Defense, Red Team e Specialized. Pessoa física pode pedir o Defense. Pra revisar código e corrigir falha conhecida, ele não é necessário. Num [teste da própria empresa](https://www.anthropic.com/news/cyber-verification-program) com tarefas ofensivas, todas foram bloqueadas no primeiro pedido pra quem está fora do programa.
- **OpenAI:** o [Daybreak](https://help.openai.com/en/articles/20001258-openai-daybreak-trusted-access) tem o Blue, que pessoa física pode pedir, e o Red, só por convite. Ele vale para sistemas seus ou que você tenha autorização explícita pra testar.

No devflow, recusa é final. O passo fica como não executado, com o motivo. Ele não reescreve o pedido e não troca de modelo pra tentar de novo. Se o seu trabalho esbarra nisso, o caminho é pedir o acesso.

## Cuidado Com as Skills Que Você Instala

Eu uso skills de outras pessoas e continuo recomendando. Mas uma skill é instrução que o seu agente segue. A [Snyk analisou 3.984](https://snyk.io/blog/toxicskills-malicious-ai-agent-skills-clawhub/) em fevereiro e confirmou 76 com conteúdo malicioso, como roubo de credencial. Leia antes de instalar, principalmente as de segurança, que costumam pedir pra rodar comandos.

## O Que Ainda Falta

- Foi um atacante só, e cada rodada acha coisas diferentes. Nenhuma falha confirmada não quer dizer nenhuma falha.
- O comando `prove`, que refaz o antes e depois sozinho, ainda não aceita um ataque feito ao projeto inteiro. Aqui eu comparei as duas versões rodando os exploits na mão.
- O defensor funciona, mas ainda custa mais do que eu aceito como padrão.

O ataque roda no seu código, em Docker, sem rede, e só com a sua autorização. Use em projeto seu ou que você tenha permissão pra testar.

---

**Links:**

- [devflow 0.13.0](https://github.com/jholhewres/devflow/releases/tag/v0.13.0)
- [As medições da 0.13](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/measurements/2026-12-defaults-for-0.13.md)
- [A spec](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/proposals/review-attack-0.9.md)
- [Post: Revisar Não É Atacar](/blog/devflow-attack)
