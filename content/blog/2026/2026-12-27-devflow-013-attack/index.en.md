---
title: "I Attacked My Own Site: devflow 0.13 and What Changed Since November"
date: 2026-12-27
tags: ["ai", "devflow", "security", "pentest", "red-team", "code-review"]
summary: "I ran the devflow 0.13 attack on this site. It confirmed 9 flaws, I fixed them, and when I attacked the fix, more showed up. In this post I show the test output and go through the study, the spec and the measurements that led to this version."
image: devflow-013-attack.jpg
reading_time: 9
---

In the [November post](/blog/devflow-attack) I explained why I put an agent to attack my code instead of only reviewing it. I ended by saying that the review tells me where to look and the attack tells me if it's true.

One part was missing: can I trust the attack's "it's true"? A test can fail for some other reason, and a fix can close only the case the exploit tried. From version 0.8 to 0.13, that is what I worked on most. The sandbox with no network was already there. What changed is how much I believe what comes out of it.

And I still hadn't done the most obvious test, which was to point the attack at this site.

![The same attack tests before and after the fix, with their controls](devflow-013-attack.en.webp)

## Red, Blue and Purple

These names come from traditional security. [NIST](https://csrc.nist.gov/glossary/term/red_team_blue_team_approach) defines the red team as a group authorized to emulate an attacker, and the blue team as the group that defends. Purple is the name used when the two [work together and share what they found](https://rapid7.com/fundamentals/what-is-a-purple-team).

I used that split to organize devflow:

- **red:** the attacker, which writes the exploit and runs it in the sandbox;
- **blue:** the defender, which takes the confirmed flaw and writes a patch for me to read. It never applies one on its own;
- **purple:** the lessons, which keep what was proven. By default they are only kept, and passing them on to the next run is optional.

It is an analogy. A real red team also tests people, processes and whether anyone notices the attack. devflow only looks at code.

## The Study and the Spec

Before writing 0.9 I stopped to read how other projects solved the same problem. The one that helped most was [Cloudflare's audit skill](https://github.com/cloudflare/security-audit-skill), which is MIT. Part of devflow's text and of the cases I use to measure the review comes from it, credited in the repository.

Two papers from this year help explain why this is worth the effort:

- [RvB](https://arxiv.org/abs/2601.19726) puts a red team and a blue team of models in rounds, each answering the other. The authors report a 90% defense success rate when hardening code against known CVEs.
- A [survey from November](https://arxiv.org/abs/2611.26601) shows that the number of disclosed vulnerabilities more than doubled in 2026, while the time from report to fix has barely moved. Finding got easier. Fixing didn't.

Out of studying those projects came a spec with a rule I didn't have before: a new feature only becomes a default if it proves a gain, with at most 20% more tokens and time, and without wrongly blocking more good changes.

In short, the versions went like this:

- **0.8:** the exploit has to say which message it will fail with. The attacker sees the result, tries again, looks for the same cause in the rest of the code and attacks the fix itself.
- **0.10 and 0.11:** the report says what was not looked at, and nothing is confirmed without a control test.
- **0.12:** the defender and the lessons arrive.
- **0.13:** fixes a bug that left real flaws unproven in Jest, Vitest, pytest, PHPUnit and Pest.

## The Wrong Blocks Were Not Wrong

To measure the review, I use changes whose answer is already known. When it blocked a change labeled as clean, I counted that as a mistake. Several of my decisions relied on that count.

But nobody had read what those blocks said. When each one was checked against the code, 17 of 20 were [real flaws the answer key didn't have](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/measurements/2026-12-what-the-review-blocks.md). The one who checked was an agent of mine, not a second person, and the page says so.

I measured everything again. No new feature passed the rule, so 0.13 turned none of them on by default. The defender is the best example: it closed the flaw all 14 times it was asked (7 cases, twice each), but used 34% to 75% more tokens. It stays off, and whoever wants it can turn it on.

## Attacking This Site

This site is a Go server, with its code [open on GitHub](https://github.com/jholhewres/jhol.dev). I ran the review first and then the attack, always on a local copy. Nothing was tested against the live site.

The attack took 16 minutes and raised 16 hypotheses:

- **9 confirmed**, each with an exploit that ran in the sandbox;
- **5 refuted** by reading the code, which already had the protection. These did not run;
- **2 not run**.

Each exploit comes with a control, which is the normal use of the same feature. In the exploit, `FAIL` means the attack worked. The control has to `PASS`, otherwise the test is just broken. This is part of the output before the fix:

```text
--- FAIL: TestAttackPageViewOversizedPath
--- PASS: TestAttackPageViewOversizedPathControl
--- FAIL: TestAttackRateLimitSpoofedHeader
--- PASS: TestAttackRateLimitSpoofedHeaderControl
--- FAIL: TestAttackRotationErasesArchive
--- PASS: TestAttackRotationErasesArchiveControl
```

The flaw that mattered most was in the visit counter. The site recorded any address requested, whether it existed or not, and rewrote the whole file on each visit. With 3 thousand requests on the local copy, memory went from 18 to 158 MB and 341 MB were written to disk. After the fix, memory stopped at 24 MB and nothing was written, because those addresses did not exist.

The review had already found that one. The attack showed that it combined with another flaw into something worse, and proved both.

Severity also needs reading. The report marked the lack of a limit on admin password attempts as critical, because the score starts from a floor per type of flaw. The password is long, so in practice the risk was much lower. I fixed it anyway.

## When the Fix Was Attacked Too

With everything fixed, I attacked the fix. It had **7 more confirmed flaws**.

Four had the same cause: I was limiting requests per address, but on IPv6 one person usually has a whole range of addresses. The domain doesn't use IPv6, and the other three were low severity or depended on running in Docker, which I don't do here. But the code is public and someone may run it differently. I fixed all seven.

I attacked once more and got another 5, none of them serious for the live site. I fixed those and stopped there. You can always run it again, so I needed a rule: stop when a round brings nothing serious that reaches what is published.

Two tests from the first attack kept showing `FAIL`, and the reason was not an open flaw. One called a function the site no longer uses. The other expected the visit to be saved right away, and now it goes to disk within 5 seconds.

I adapted both and asked an agent that had not written the fix to check them. It approved one and rejected the other: the flaw was closed, but my test would pass even if it came back. I wrote another one, and only accepted it after putting the problem back in three different ways and seeing the test fail when it should.

A `PASS` alone doesn't prove much. I need to have seen that test fail.

## The Model Decides Too

In November I wrote a section called "Why the Model Doesn't Refuse", and gave the credit to the format: test, sandbox and authorization. Today I would write it differently. The format makes clear what is being asked, but the provider's policy also decides, and it has changed a lot. This is what their pages said on December 27, 2026:

- **Anthropic:** the [Cyber Verification Program](https://support.claude.com/en/articles/14604842-real-time-cyber-safeguards-on-claude) has three tiers: Defense, Red Team and Specialized. Individuals can apply for Defense. You don't need it to review code or patch a known issue. In [the company's own test](https://www.anthropic.com/news/cyber-verification-program) with offensive tasks, all of them were blocked on the first prompt for those outside the program.
- **OpenAI:** [Daybreak](https://help.openai.com/en/articles/20001258-openai-daybreak-trusted-access) has Blue, which individuals can apply for, and Red, by invitation only. It covers systems you own or are explicitly authorized to test.

In devflow, a refusal is final. The step is recorded as not run, with the reason. It doesn't reword the request and doesn't switch models to try again. If your work runs into this, the way forward is to apply for access.

## Be Careful With the Skills You Install

I use other people's skills and still recommend them. But a skill is an instruction your agent follows. [Snyk scanned 3,984](https://snyk.io/blog/toxicskills-malicious-ai-agent-skills-clawhub/) in February and confirmed 76 with malicious content, such as credential theft. Read before installing, especially the security ones, which often ask to run commands.

## What Is Still Missing

- It was a single attacker, and each run finds different things. No confirmed flaw doesn't mean no flaw.
- The `prove` command, which redoes the before and after on its own, doesn't yet accept an attack made on the whole project. Here I compared the two versions by running the exploits by hand.
- The defender works, but it still costs more than I accept as a default.

The attack runs on your code, in Docker, with no network, and only with your authorization. Use it on a project of yours or one you have permission to test.

---

**Links:**

- [devflow 0.13.0](https://github.com/jholhewres/devflow/releases/tag/v0.13.0)
- [The 0.13 measurements](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/measurements/2026-12-defaults-for-0.13.md)
- [The spec](https://github.com/jholhewres/devflow/blob/v0.13.0/docs/proposals/review-attack-0.9.md)
- [Post: Reviewing Is Not Attacking](/blog/devflow-attack)
