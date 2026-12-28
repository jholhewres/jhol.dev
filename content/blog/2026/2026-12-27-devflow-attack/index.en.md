---
title: "Reviewing Is Not Attacking: How I Stopped Trusting the Review Alone"
date: 2026-12-27
tags: ["ai", "devflow", "security", "code-review", "pentest", "red-team"]
summary: "I reviewed security with the best skills I found and thought I was covered. In November I set an agent to attack the code, and it confirmed 12 flaws the reviews had missed. Since then I improved the proof, attacked this site and then attacked the fix itself."
image: devflow-attack.jpg
reading_time: 9
aliases: ["devflow-013-attack"]
---

In the [Devflow post](/blog/devpit-devflow) I said I built the review by putting together the best skills I found, including the security ones. Every change went through a security reviewer, it listed the risks and I fixed what made sense. I thought I was covered.

That lasted until November, when in a pentest task I found a silly flaw that had made it through several reviews. So I decided to try something else: instead of asking an agent to review, I asked it to attack. Each suspicion had to become an exploit, written as a test and running in a sandbox with no network. If the exploit worked, the flaw was real.

I ran this on a real piece of an AI service that was already in production. It confirmed 12 flaws, each with a test as proof. None of them had shown up in the reviews.

![Review and attack: the review points to risks, the attack turns each one into a test and runs it](devflow-attack.webp)

## Why the Skills Didn't Catch Them

The security skills are good, and I still use them. But they do one thing: the model reads the change with a checklist in mind and points out what looks wrong. That has three limits I only saw later.

The first is that reading is not running. Almost every flaw depended on how a library actually behaves: a URL with a user embedded in it that the validation read one way and the parser another, a database connection that accepted any TLS certificate, a regex that hung on an unclosed `<script`. Reading, the model may even get suspicious, but the suspicion turns into one more "consider validating this input". Running, the exploit works or it doesn't.

The second is that the review looks at the diff. The attack starts from a goal, like "make the server fetch a URL I chose", and follows the data through the code. That regex was outside the changed lines: the change only started sending user text to a function that already existed.

The third is that a review finding is just text. Writing "possible SSRF" costs the same as writing "nothing found". In the attack, each suspicion ends up confirmed, refuted or not run, with the reason. On that piece there were 12 confirmed and 8 refuted, and the refuted ones would have been eight alerts for me to investigate by hand.

## Memory Made More Difference Than the Model

The attacker isn't consistent. On the same range of commits, there were runs that confirmed nothing.

What fixed it was keeping what each run tried. A refuted suspicion doesn't come back while its code doesn't change, and one left open runs again on the next run. With that, the confirmed ones kept going up: 0, 4, 7, 9 and 12. A skill starts from zero every time.

## What Went Wrong Along the Way

Building a tool that attacks code has a side effect: it attacks you too.

The sandbox brought my computer down three times. When a test ran past its time, the code sent a `kill` to the test's process group, and my distribution's version of `kill` read that as "all of the user's processes". The attacker's first victim was me.

Then the reviewer that was supposed to be read-only ran docker on my machine. The option I used to limit its tools only added permissions, it didn't take any away. Today it starts with no terminal at all.

And every time I wrote a filter as a list of what is forbidden, the next review found a new way through. The fix was always the same: flip it into a list of what is allowed.

## Can I Trust the Attack?

The attack became an optional stage in devflow, after the review. But one part was missing. A test can fail for some other reason, and a fix can close only the case the exploit tried. Up to version 0.13, the current one, that is what I worked on most:

- the exploit has to say which message it will fail with;
- nothing is confirmed without a **control test**, which is the normal use of the same feature and has to pass;
- the same cause is searched for in the rest of the code, and the fix itself is attacked;
- the report says what was not looked at.

I also used a split that security already had. [NIST](https://csrc.nist.gov/glossary/term/red_team_blue_team_approach) defines the red team as a group authorized to emulate an attacker, and the blue team as the one that defends. In devflow, red is the attacker and blue is a defender, which writes a patch for me to read and never applies it on its own. Purple, when the two [work together](https://rapid7.com/fundamentals/what-is-a-purple-team), became the lessons kept from each run. It is an analogy: a real red team also tests people and processes.

Part of this came from studying other projects, mainly [Cloudflare's audit skill](https://github.com/cloudflare/security-audit-skill), which is credited in the repository. And it came with a rule: a new feature only becomes a default if it proves a gain, with at most 20% more tokens and time. The defender closed the flaw all 14 times it was asked (7 cases, twice each), but used 34% to 75% more tokens. It stays off.

Measuring corrected me too. I counted it as a mistake when the review blocked a change labeled as clean, until each block was checked against the code: 17 of 20 were [real flaws the answer key didn't have](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/measurements/2026-12-what-the-review-blocks.md). The one who checked was an agent of mine, not a second person.

## Then I Attacked This Site

The most obvious test was still missing. This site is a Go server, with its code [open on GitHub](https://github.com/jholhewres/jhol.dev). I ran the review first and then the attack, always on a local copy. Nothing was tested against the live site.

The attack took 16 minutes and raised 16 hypotheses: **9 confirmed**, each with an exploit that ran in the sandbox, 5 refuted by reading the code and 2 not run. This is part of the output before the fix. In the exploit, `FAIL` means the attack worked:

```text
--- FAIL: TestAttackPageViewOversizedPath
--- PASS: TestAttackPageViewOversizedPathControl
--- FAIL: TestAttackRateLimitSpoofedHeader
--- PASS: TestAttackRateLimitSpoofedHeaderControl
```

The flaw that mattered most was in the visit counter. The site recorded any address requested, whether it existed or not, and rewrote the whole file on each visit. With 3 thousand requests on the local copy, memory went from 18 to 158 MB and 341 MB were written to disk. After the fix, memory stopped at 24 MB and nothing was written, because those addresses did not exist.

The review had already found that one. The attack showed that it combined with another flaw into something worse, and proved both.

![The same attack tests before and after the fix, with their controls](before-after.en.webp)

## Then I Attacked the Fix

With everything fixed, I attacked the fix. It had **7 more confirmed flaws**. Four had the same cause: I was limiting requests per address, but on IPv6 one person usually has a whole range of addresses. The domain doesn't use IPv6, and the other three were low severity or depended on running in Docker, which I don't do here. But the code is public and someone may run it differently. I fixed all seven.

I attacked once more and got another 5, none of them serious for the live site. I fixed those and stopped there. You can always run it again, so I needed a rule: stop when a round brings nothing serious that reaches what is published.

Two tests from the first attack showed `FAIL` after the fix, with no open flaw: the fix had changed what they measured. I adapted both and asked an agent that had not written the fix to check them. It approved one and rejected the other, because my test would pass even if the flaw came back. I wrote another one, and only accepted it after putting the problem back in three different ways and seeing the test fail when it should.

A `PASS` alone doesn't prove much. I need to have seen that test fail.

## The Model Decides Too

Writing the exploit as a test, in a sandbox and with authorization, makes clear what is being asked. But whether the model helps is also decided by the provider's policy. This is what their pages said on December 27, 2026:

- **Anthropic:** the [Cyber Verification Program](https://support.claude.com/en/articles/14604842-real-time-cyber-safeguards-on-claude) has three tiers: Defense, Red Team and Specialized. Individuals can apply for Defense. You don't need it to review code or patch a known issue.
- **OpenAI:** [Daybreak](https://help.openai.com/en/articles/20001258-openai-daybreak-trusted-access) has Blue, which individuals can apply for, and Red, by invitation only. It covers systems you own or are explicitly authorized to test.

In devflow, a refusal is final. The step is recorded as not run, with the reason, and it doesn't reword the request or switch models to try again. If your work runs into this, the way forward is to apply for access.

## Where It Is

It's not magic. A run takes a few minutes, needs docker, and each one finds different things. No confirmed flaw doesn't mean no flaw. The command that redoes the before and after on its own doesn't yet accept an attack on the whole project: on this site, I compared the two versions by hand.

And a word of care about skills, which I still recommend: they are instructions your agent follows. [Snyk scanned 3,984](https://snyk.io/blog/toxicskills-malicious-ai-agent-skills-clawhub/) and confirmed 76 with malicious content. Read before installing.

The review is still the first filter. It tells me where to look, and the attack tells me if it's true. What I learned later is that "it's true" needs proof too.

All of this is in [devflow 0.13.0](https://github.com/jholhewres/devflow/releases/tag/v0.13.0), which works in any agent that speaks MCP: Claude Code, Codex, Cursor, Gemini CLI and devpit. Use it on a project of yours or one you have permission to test.

---

**Links:**

- [devflow on GitHub](https://github.com/jholhewres/devflow)
- [The 0.13 measurements](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/measurements/2026-12-defaults-for-0.13.md)
- [Post: Devflow, From Agent Skills to a Development Flow](/blog/devpit-devflow)
