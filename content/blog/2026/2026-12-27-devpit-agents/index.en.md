---
title: "devpit Agents: What I Learned Looking for a Way to Run Several Projects"
date: 2026-12-27
tags: ["ai", "devpit", "agents", "orchestration", "workflow", "memory"]
summary: "I went through several tools looking for a way to work on many projects at the same time. Each one solved a piece: context, memory, flow, review, pentest, evidence. In this post I tell what I kept from each one and how it became devpit Agents."
image: devpit-agents.jpg
reading_time: 7
---

I have been working with software for more than 15 years, the last 5 of them studying AI, and my question has been the same: how to run several projects at once without losing the thread of any of them.

I answered it in pieces. Every tool I made came from something that was getting in my way at that moment, and the next one almost always started where the previous one stopped. **devpit Agents** is the newest. It doesn't replace the others, but it was made with what I learned from all of them.

In this post I go through that path and say what is in each product today, because not everything I use is in Agents.

![devpit Agents: a review session in the browser and a permission request on the phone, with fictitious data](devpit-agents.en.webp)

## What I Needed

If I put together everything I missed along the way, the list looks like this:

- **context**: the session knowing which project it is in before touching it;
- **memory**: not explaining the same thing twice;
- **routines**: what repeats running without me having to remember it;
- **precision**: a clear request, with a beginning and an end;
- **development flow**: stages, instead of one giant prompt;
- **review**: someone looking at the change before I do;
- **pentest**: someone trying to break what passed the review;
- **evidence**: proof that it is finished, not just the agent saying so.

No tool gave me all of that at once. I also didn't know this was the list when I started.

## Context and Memory Came First

[DevClaw](/blog/devclaw-lightweight-ai-agent) is the open source agent I built in 2025. It is where I understood, in practice, that the model is only one part. What goes into the context, [what leaves it when you compact](/blog/devclaw-lcm-context-management) and [what is kept](/blog/devclaw-mempalace-turboquant-kg-memory) matter just as much. The project is archived today, but a lot of what I do still comes from there.

[Anchored](/blog/anchored-cross-tool-ai-memory-mcp) came out of that. The memories of my projects were stuck in a single tool, and switching tools meant starting over. It became a local memory that all of them read and write. Then came the harder part: [separating what is personal, what belongs to the project and what belongs to the team](/blog/anchored-scoped-memory-curation-team-sync). Memory without scope gets in the way almost as much as having no memory.

With that I managed to put together a [workflow](/blog/ai-coding-workflow-two-models-anchored) that worked, except that it lived in my head and in a pile of open terminals.

## Then, a Place to Work

[devpit](/blog/devpit-agentic-development-environment) was that place: a desktop app with one space per project, with terminal, board, files and notes. On top of it came the [Orchestrator](/blog/devpit-orchestrator-sessions-workflow), a chat that sees all the projects and opens the sessions for me.

Routines came in there too, with [schedules and the Assistant mode](/blog/devpit-orchestrating-agents). And it is where I understood precision. A session that starts clean, with the full request and only the context of that task, works better than one carrying a whole conversation.

## Flow, Review, Pentest and Evidence

What was missing was for the work to have stages. [Devflow](/blog/devpit-devflow) came from the skills I was using separately, and it takes a change from the brief to completion, through context, plan, execution and review.

The most important thing in it, for me, is the gate at the end. Work is only called done with the checks green after the last change, each acceptance criterion proven and no blocking finding in the review. Without evidence, it isn't finished.

Later I learned that [reviewing is not attacking](/blog/devflow-attack), and Devflow got a stage where an agent tries to exploit the change in a sandbox. It is optional and only runs with authorization.

All of that is in Devflow, which runs inside devpit desktop and in other agents that speak MCP. **devpit Agents doesn't have those stages today.** It doesn't require a review, doesn't run a pentest and doesn't ask for proof to close a task. I'd rather make that clear, because it is the part of my work that stays on the desktop.

## What Was Still Missing

devpit desktop lives on my machine. When I step away, the questions from the sessions reach me on Telegram, but the work itself I only see there. I wanted something else: to open the browser, from anywhere, talk to a team of agents and see the work running on my computer.

**[devpit Agents](https://agents.devpit.app)** is that. It is a web app, and the piece that makes it work is a small program I install on the computer, the **node**:

```
    browser or phone
            │
      devpit Agents         conversations, tasks, memory, schedules
            │
     ┌──────┴──────┐
    node          node      one on each paired computer
     │             │
  sessions      sessions    in the folders I allowed
```

The app decides and records, and the node runs. No session runs in the cloud.

## How It Works

I talk to an **Assistant**. It answers or hands the work to an agent, and it can hand it to several at once. Each agent has its own role and instructions, and when it finishes it reports back to whoever asked.

When the work is code, the agent opens a real session on the computer, and I follow the terminal live in the browser. I can see who is working, who is idle and who is waiting for me.

Terminal sessions open with Claude Code today. The Assistant and the conversation agents also accept Codex and OpenCode, with your own API key.

From my list, this is what it already has:

- **context**: an agent can read a project and save a profile of it, which is used in the next tasks;
- **memory**: it has a scope (you, agent, project, company) and shows where each one came from. You can read it, correct it, forget it and export it;
- **routines**: a schedule runs once, at intervals, or on the days and times I choose. **NanoBots** do a single small job, like reading the support inbox and telling what came in;
- **precision**: each agent takes care of its part, and I choose how much it can do on its own, from asking permission for everything to full access. The request says what the agent wants to do, and I can approve it from the phone.

## What Stays Where

The project files, the Claude Code login and its history stay on the computer. The live terminal only passes through the service.

devpit Agents stores the conversations, the tasks, the memory, the schedules, the record of what the agents did and the last lines of ended sessions. Conversations, activity and memory can contain parts of your code. You choose which folders to allow, and hidden and system folders are closed by default.

The node is [open source](https://github.com/jholhewres/devpit-agents-node), under the Apache 2.0 license, so you can read exactly what runs on your machine. The web app is not open source.

## Where It Stands

devpit Agents is just getting started. The computer needs to be on to work, and the Windows installer is not signed yet. The node runs on Linux, macOS and Windows.

Today the app is free with a devpit account, and the plan is for it to be freemium: a free tier, and paid plans for those who need more. The node, the engine that runs everything on your computer, is open source and will stay open, getting updates.

What I take from this path is that the model changes all the time, and what holds the work together is what is around it: the right context, a memory you can trust, a clear request and proof at the end. I still use more than one tool to have all of that, but today I know what I am looking for.

If you want to try it, just create the account and pair a computer. And if something doesn't work, let me know.

---

**Links:**

- [devpit Agents](https://agents.devpit.app)
- [devpit Agents node on GitHub](https://github.com/jholhewres/devpit-agents-node)
- [devpit desktop on GitHub](https://github.com/jholhewres/devpit)
- [Devflow on GitHub](https://github.com/jholhewres/devflow)
- [Anchored on GitHub](https://github.com/jholhewres/anchored)
- [Post: Many Agents, One View](/blog/devpit-orchestrating-agents)
- [Post: Reviewing Is Not Attacking](/blog/devflow-attack)
