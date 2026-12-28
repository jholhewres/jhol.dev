---
title: "Revisar Não É Atacar: Como Eu Parei de Confiar Só na Revisão"
date: 2026-12-27
tags: ["ai", "devflow", "security", "code-review", "pentest", "red-team"]
summary: "Eu revisava segurança com as melhores skills que encontrei e achava que estava coberto. Em novembro coloquei um agente pra atacar o código, e ele confirmou 12 falhas que as revisões não tinham pegado. De lá pra cá melhorei a prova, ataquei este site e depois ataquei a própria correção."
image: devflow-attack.jpg
reading_time: 9
aliases: ["devflow-013-attack"]
---

No [post do Devflow](/blog/devpit-devflow) eu contei que montei a revisão juntando as melhores skills que encontrei, inclusive as de segurança. Toda mudança passava por um revisor de segurança, ele listava os riscos e eu corrigia o que fazia sentido. Eu achava que estava coberto.

Até que, em novembro, numa task de pentest, achei uma falha besta que tinha passado por várias revisões. Aí resolvi testar outra coisa: em vez de pedir pra um agente revisar, pedi pra ele atacar. Cada suspeita precisava virar um exploit, escrito como teste e rodando num sandbox sem rede. Se o exploit funcionasse, a falha existia.

Rodei isso num trecho real de um serviço de IA que já estava em produção. Ele confirmou 12 falhas, todas com um teste como prova. Nenhuma tinha aparecido nas revisões.

![Revisar e atacar: a revisão aponta riscos, o ataque transforma cada um num teste e roda](devflow-attack.webp)

## Por Que as Skills Não Pegaram

As skills de segurança são boas, e eu continuo usando. Mas elas fazem uma coisa: o modelo lê a mudança com um checklist na cabeça e aponta o que parece errado. Isso tem três limites que eu só vi depois.

O primeiro é que ler não é executar. Quase todas as falhas dependiam de como uma biblioteca se comporta de verdade: uma URL com usuário embutido que a validação lia de um jeito e o parser de outro, uma conexão com o banco que aceitava qualquer certificado TLS, uma regex que travava com um `<script` sem fechar. Lendo, o modelo até desconfia, mas a desconfiança vira mais um "considere validar essa entrada". Rodando, o exploit funciona ou não.

O segundo é que a revisão olha o diff. O ataque parte de um objetivo, tipo "fazer o servidor buscar uma URL que eu escolhi", e segue o dado pelo código. Aquela regex estava fora das linhas alteradas: a mudança só passou a mandar texto do usuário pra uma função que já existia.

O terceiro é que um achado de revisão é só texto. Escrever "possível SSRF" custa o mesmo que escrever "nada encontrado". No ataque, cada suspeita termina confirmada, refutada ou não executada, com o motivo. Naquele trecho foram 12 confirmadas e 8 refutadas, e as refutadas seriam oito alertas pra eu investigar na mão.

## A Memória Fez Mais Diferença Que o Modelo

O atacante não é estável. Na mesma faixa de commits, teve rodada que não confirmou nada.

O que resolveu foi guardar o que cada rodada tentou. Uma suspeita refutada não volta enquanto o código dela não muda, e uma que ficou em aberto roda de novo na próxima. Com isso, as confirmadas foram subindo: 0, 4, 7, 9 e 12. Uma skill começa do zero toda vez.

## O Que Deu Errado no Caminho

Construir uma ferramenta que ataca código tem um efeito colateral: ela também te ataca.

O sandbox derrubou o meu computador três vezes. Quando um teste passava do tempo, o código mandava um `kill` pro grupo de processos do teste, e a versão do `kill` da minha distribuição lia aquilo como "todos os processos do usuário". A primeira vítima do atacante fui eu.

Depois, o revisor que devia ser só leitura rodou docker na minha máquina. A opção que eu usava pra limitar as ferramentas dele só acrescentava permissões, não tirava nenhuma. Hoje ele abre sem terminal nenhum.

E toda vez que eu escrevi um filtro como lista do que é proibido, a revisão seguinte achou um jeito novo de passar. A solução foi sempre a mesma: inverter pra uma lista do que é permitido.

## Dá Pra Confiar no Ataque?

O ataque virou uma etapa opcional do devflow, depois da revisão. Só que faltava uma parte. Um teste pode falhar por outro motivo, e uma correção pode fechar só o caso que o exploit testou. Até a versão 0.13, que é a atual, foi nisso que eu mais trabalhei:

- o exploit precisa dizer com que mensagem vai falhar;
- nada é confirmado sem um **teste de controle**, que é o uso normal da mesma função e precisa passar;
- a mesma causa é procurada no resto do código, e a própria correção é atacada;
- o relatório diz o que não foi olhado.

Também usei a divisão que a segurança já tinha. O [NIST](https://csrc.nist.gov/glossary/term/red_team_blue_team_approach) define o red team como um grupo autorizado a imitar um atacante, e o blue team como o que defende. No devflow, o red é o atacante e o blue é um defensor, que escreve um patch pra eu ler e nunca aplica sozinho. O purple, quando os dois [trabalham juntos](https://rapid7.com/fundamentals/what-is-a-purple-team), virou as lições que ficam guardadas de cada rodada. É uma analogia: um red team de verdade também testa pessoas e processos.

Parte disso veio de estudar outros projetos, principalmente a [skill de auditoria da Cloudflare](https://github.com/cloudflare/security-audit-skill), que tem crédito no repositório. E veio com uma regra: recurso novo só vira padrão se provar ganho, com no máximo 20% a mais de tokens e de tempo. O defensor fechou a falha nas 14 vezes em que foi chamado (7 casos, duas vezes cada), mas gastou de 34% a 75% mais tokens. Continua desligado.

Medir também me corrigiu. Eu contava como erro quando a revisão bloqueava uma mudança dada como limpa, até cada bloqueio ser conferido no código: 17 de 20 eram [falhas reais que o gabarito não tinha](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/measurements/2026-12-what-the-review-blocks.md). Quem conferiu foi um agente meu, não uma segunda pessoa.

## Aí Eu Ataquei Este Site

Faltava o teste mais óbvio. Este site é um servidor em Go, com código [aberto no GitHub](https://github.com/jholhewres/jhol.dev). Rodei primeiro a revisão e depois o ataque, sempre numa cópia local. Nada foi testado contra o site no ar.

O ataque levou 16 minutos e levantou 16 hipóteses: **9 confirmadas**, cada uma com um exploit que rodou no sandbox, 5 refutadas pela leitura do código e 2 não executadas. Esta é parte da saída antes da correção. No exploit, `FAIL` quer dizer que o ataque funcionou:

```text
--- FAIL: TestAttackPageViewOversizedPath
--- PASS: TestAttackPageViewOversizedPathControl
--- FAIL: TestAttackRateLimitSpoofedHeader
--- PASS: TestAttackRateLimitSpoofedHeaderControl
```

A falha que mais importava estava na contagem de visitas. O site gravava qualquer endereço pedido, existisse ou não, e reescrevia o arquivo inteiro a cada visita. Com 3 mil pedidos na cópia local, a memória foi de 18 para 158 MB e o disco recebeu 341 MB de escrita. Depois da correção, a memória parou em 24 MB e nada foi gravado, porque aqueles endereços não existiam.

Essa a revisão já tinha achado. O ataque mostrou que ela se juntava com outra e ficava pior, e provou as duas.

![Os mesmos testes de ataque antes e depois da correção, com os controles](before-after.pt.webp)

## Depois Ataquei a Correção

Com tudo corrigido, ataquei a correção. Ela tinha **mais 7 falhas confirmadas**. Quatro tinham a mesma causa: eu limitava pedidos por endereço, mas em IPv6 uma pessoa costuma ter uma faixa inteira de endereços. O domínio não usa IPv6, e as outras três eram de gravidade baixa ou dependiam de rodar em Docker, que eu não uso aqui. Mas o código é público e alguém pode rodar de outro jeito. Corrigi as sete.

Ataquei mais uma vez e vieram outras 5, todas sem gravidade pro site no ar. Corrigi e parei ali. Sempre dá pra rodar de novo, então eu precisava de um critério: parar quando uma rodada não traz nada sério que alcance o que está publicado.

Dois testes do primeiro ataque deram `FAIL` depois da correção, sem ter falha aberta: a correção mudou o que eles mediam. Adaptei os dois e pedi pra um agente que não tinha escrito a correção conferir. Ele aprovou um e reprovou o outro, porque o meu teste passaria mesmo se a falha voltasse. Escrevi outro, e só aceitei depois de recolocar o problema de três jeitos e ver o teste falhar quando devia.

Um `PASS` sozinho não prova muita coisa. Eu preciso ter visto aquele teste falhar.

## O Modelo Também Decide

Escrever o exploit como teste, num sandbox e com autorização, deixa claro o que está sendo pedido. Mas quem decide se o modelo ajuda é também a política do fornecedor. Isto é o que as páginas deles diziam em 27 de dezembro de 2026:

- **Anthropic:** o [Cyber Verification Program](https://support.claude.com/en/articles/14604842-real-time-cyber-safeguards-on-claude) tem três níveis: Defense, Red Team e Specialized. Pessoa física pode pedir o Defense. Pra revisar código e corrigir falha conhecida, ele não é necessário.
- **OpenAI:** o [Daybreak](https://help.openai.com/en/articles/20001258-openai-daybreak-trusted-access) tem o Blue, que pessoa física pode pedir, e o Red, só por convite. Ele vale para sistemas seus ou que você tenha autorização explícita pra testar.

No devflow, recusa é final. O passo fica como não executado, com o motivo, e ele não reescreve o pedido nem troca de modelo pra tentar de novo. Se o seu trabalho esbarra nisso, o caminho é pedir o acesso.

## Onde Ele Está

Não é mágica. Uma rodada leva uns minutos, precisa de docker, e cada uma acha coisas diferentes. Nenhuma falha confirmada não quer dizer nenhuma falha. O comando que refaz o antes e depois sozinho ainda não aceita um ataque ao projeto inteiro: neste site, eu comparei as duas versões na mão.

E um cuidado com as skills, que eu continuo recomendando: elas são instruções que o seu agente segue. A [Snyk analisou 3.984](https://snyk.io/blog/toxicskills-malicious-ai-agent-skills-clawhub/) e confirmou 76 com conteúdo malicioso. Leia antes de instalar.

A revisão continua sendo o primeiro filtro. Ela me diz onde olhar, e o ataque me diz se é verdade. O que eu aprendi depois é que o "é verdade" também precisa de prova.

Tudo isso está no [devflow 0.13.0](https://github.com/jholhewres/devflow/releases/tag/v0.13.0), que funciona em qualquer agente que fale MCP: Claude Code, Codex, Cursor, Gemini CLI e o devpit. Use em projeto seu ou que você tenha permissão pra testar.

---

**Links:**

- [devflow no GitHub](https://github.com/jholhewres/devflow)
- [As medições da 0.13](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/measurements/2026-12-defaults-for-0.13.md)
- [Post: Devflow, de Skills Para Agentes a um Fluxo de Desenvolvimento](/blog/devpit-devflow)
