---
title: "devpit Agents: O Que Eu Aprendi Procurando um Jeito de Tocar Vários Projetos"
date: 2026-12-27
tags: ["ai", "devpit", "agents", "orchestration", "workflow", "memory"]
summary: "Passei por várias ferramentas procurando um jeito de trabalhar em muitos projetos ao mesmo tempo. Cada uma resolveu um pedaço: contexto, memória, fluxo, revisão, pentest, evidência. Neste post eu conto o que ficou de cada uma e como isso virou o devpit Agents."
image: devpit-agents.jpg
reading_time: 7
---

Trabalho com software há mais de 15 anos, os últimos 5 estudando IA, e a minha pergunta tem sido a mesma: como tocar vários projetos ao mesmo tempo sem perder o fio de nenhum.

Eu fui respondendo aos pedaços. Cada ferramenta que eu fiz nasceu de uma coisa que estava me atrapalhando naquele momento, e quase sempre a seguinte começou onde a anterior parava. O **devpit Agents** é a mais nova delas. Ele não substitui as outras, mas foi feito com o que eu aprendi em todas.

Neste post eu conto esse caminho e digo o que está em cada produto hoje, porque nem tudo que eu uso está no Agents.

![devpit Agents: uma sessão de revisão no navegador e um pedido de permissão no celular, com dados fictícios](devpit-agents.pt.webp)

## O Que Eu Precisava

Se eu juntar tudo que me fez falta nesse tempo, a lista fica assim:

- **contexto**: a sessão saber em que projeto está antes de mexer nele;
- **memória**: não explicar a mesma coisa duas vezes;
- **rotinas**: o que se repete rodar sem eu lembrar;
- **precisão**: um pedido claro, com começo e fim;
- **fluxo de desenvolvimento**: etapas, em vez de um prompt gigante;
- **review**: alguém olhar a mudança antes de mim;
- **pentest**: alguém tentar quebrar o que passou na revisão;
- **evidências**: uma prova de que terminou, não só o agente dizendo que terminou.

Nenhuma ferramenta me deu tudo isso de uma vez. Eu também não sabia que a lista era essa quando comecei.

## Contexto e Memória Vieram Primeiro

O [DevClaw](/blog/devclaw-lightweight-ai-agent) é o agente open source que eu construí em 2025. Foi nele que eu entendi, na prática, que o modelo é só uma parte. O que entra no contexto, [o que sai na hora de compactar](/blog/devclaw-lcm-context-management) e [o que fica guardado](/blog/devclaw-mempalace-turboquant-kg-memory) pesam tanto quanto ele. Hoje o projeto está arquivado, mas muita coisa que eu faço ainda vem dali.

O [Anchored](/blog/anchored-cross-tool-ai-memory-mcp) saiu desse aprendizado. As memórias dos meus projetos estavam presas numa ferramenta só, e trocar de ferramenta era começar de novo. Ele virou uma memória local que todas elas leem e escrevem. Depois veio a parte mais difícil: [separar o que é pessoal, do projeto e do time](/blog/anchored-scoped-memory-curation-team-sync). Memória sem escopo atrapalha quase tanto quanto não ter memória.

Com isso eu consegui montar um [fluxo de trabalho](/blog/ai-coding-workflow-two-models-anchored) que funcionava, só que ele morava na minha cabeça e em um monte de terminal aberto.

## Depois, um Lugar Pra Trabalhar

O [devpit](/blog/devpit-agentic-development-environment) foi esse lugar: um app desktop com um espaço por projeto, com terminal, quadro, arquivos e notas. Em cima dele veio o [Orquestrador](/blog/devpit-orchestrator-sessions-workflow), um chat que enxerga todos os projetos e abre as sessões pra mim.

As rotinas entraram aí também, com os [agendamentos e o modo Assistant](/blog/devpit-orchestrating-agents). E foi onde eu entendi a precisão. Uma sessão que começa limpa, com o pedido completo e só o contexto daquela tarefa, trabalha melhor do que uma que carrega uma conversa inteira.

## Fluxo, Review, Pentest e Evidências

Faltava o trabalho ter etapas. O [Devflow](/blog/devpit-devflow) nasceu das skills que eu usava soltas e leva uma mudança do briefing até a conclusão, passando por contexto, plano, execução e revisão.

O que ele tem de mais importante pra mim é o gate no final. Um trabalho só é dado como concluído com os checks verdes depois da última mudança, cada critério de aceite provado e nenhum achado bloqueante na revisão. Sem evidência, não terminou.

Depois eu aprendi que [revisar não é atacar](/blog/devflow-attack), e o Devflow ganhou uma etapa em que um agente tenta explorar a mudança num sandbox. É opcional e só roda com autorização.

Tudo isso está no Devflow, que roda dentro do devpit desktop e em outros agentes que falam MCP. **O devpit Agents não tem essas etapas hoje.** Ele não obriga revisão, não roda pentest e não cobra prova pra encerrar uma tarefa. Prefiro deixar isso claro, porque é a parte do meu trabalho que continua no desktop.

## O Que Ainda Faltava

O devpit desktop vive na minha máquina. Quando eu saio dela, as perguntas das sessões chegam no Telegram, mas o trabalho em si eu só vejo ali. Eu queria outra coisa: abrir o navegador, de qualquer lugar, falar com um time de agentes e ver o trabalho rodando no meu computador.

O **[devpit Agents](https://agents.devpit.app)** é isso. É um app web, e a peça que faz ele funcionar é um programa pequeno que eu instalo no computador, o **nó**:

```
   navegador ou celular
            │
      devpit Agents         conversas, tarefas, memória, agendamentos
            │
     ┌──────┴──────┐
     nó            nó       um em cada computador pareado
     │             │
  sessões       sessões     nas pastas que eu liberei
```

O app decide e registra, e o nó executa. Nenhuma sessão roda na nuvem.

## Como Funciona

Eu falo com um **Assistente**. Ele responde ou passa o trabalho pra um agente, e pode passar pra vários de uma vez. Cada agente tem uma função e instruções próprias, e quando termina conta o resultado pra quem pediu.

Quando o trabalho é código, o agente abre uma sessão de verdade no computador, e eu acompanho o terminal ao vivo pelo navegador. Dá pra ver quem está trabalhando, quem está ocioso e quem está esperando por mim.

As sessões no terminal hoje abrem com o Claude Code. O Assistente e os agentes de conversa também aceitam Codex e OpenCode, com a sua chave de API.

Da minha lista, o que já está nele:

- **contexto**: um agente pode ler um projeto e salvar um perfil dele, que serve pras próximas tarefas;
- **memória**: tem escopo (você, agente, projeto, empresa) e mostra de onde veio cada uma. Dá pra ler, corrigir, esquecer e exportar;
- **rotinas**: um agendamento roda uma vez, em intervalos ou nos dias e horários que eu escolher. Os **NanoBots** fazem uma tarefa pequena só, como ler a caixa de entrada do suporte e contar o que chegou;
- **precisão**: cada agente cuida da sua parte, e eu escolho o quanto ele pode fazer sozinho, de pedir permissão pra tudo até acesso total. O pedido diz o que ele quer fazer, e dá pra aprovar pelo celular.

## O Que Fica Onde

No computador ficam os arquivos dos projetos, o login e o histórico do Claude Code. O terminal ao vivo só passa pelo serviço.

O devpit Agents guarda as conversas, as tarefas, a memória, os agendamentos, o registro do que os agentes fizeram e as últimas linhas das sessões encerradas. Conversas, atividade e memória podem conter trechos do seu código. As pastas quem libera é você, e as ocultas e as do sistema ficam fechadas por padrão.

O nó é [open source](https://github.com/jholhewres/devpit-agents-node), com licença Apache 2.0, então dá pra ler exatamente o que roda na sua máquina. O app web não é open source.

## Onde Ele Está

O devpit Agents está no começo. O computador precisa estar ligado pra trabalhar, e o instalador do Windows ainda não é assinado. O nó roda no Linux, no macOS e no Windows.

Hoje o app é grátis com uma conta do devpit, e o plano é ele ser freemium: uma parte grátis e planos pagos pra quem precisar de mais. O nó, que é o motor que roda tudo no seu computador, é open source e vai continuar aberto, recebendo atualizações.

O que eu levo desse caminho é que o modelo muda o tempo todo, e o que segura o trabalho é o que está em volta dele: o contexto certo, uma memória em que dá pra confiar, um pedido claro e uma prova no final. Eu ainda uso mais de uma ferramenta pra ter tudo isso, mas hoje eu sei o que estou procurando.

Se quiser testar, é só criar a conta e parear um computador. E se alguma coisa não funcionar, me conta.

---

**Links:**

- [devpit Agents](https://agents.devpit.app)
- [Nó do devpit Agents no GitHub](https://github.com/jholhewres/devpit-agents-node)
- [devpit desktop no GitHub](https://github.com/jholhewres/devpit)
- [Devflow no GitHub](https://github.com/jholhewres/devflow)
- [Anchored no GitHub](https://github.com/jholhewres/anchored)
- [Post: Muitos Agentes, Uma Visão](/blog/devpit-orchestrating-agents)
- [Post: Revisar Não É Atacar](/blog/devflow-attack)
