# Authoring Conventions

This book explains why AI systems are built the way they are. A chapter has
done its job when a reader can say what problem a design solves, what was tried
before it, and what it costs, and when reading it felt like being walked
through a system by someone who built one. This file says how chapters are
written so that both hold.

## The reader

The book has one reader: a strong software engineer who is new to machine
learning. They know systems, complexity, and distributed computing. They do not
know what a loss, a policy, or an embedding matrix is. A chapter that assumes
they do reads as steep, and a chapter that explains what a mutex is reads as
slow. Every chapter is written for this reader, including the late ones.

## What a chapter does

**It starts from something the reader already has.** A program they could
write, a system they have operated, or the previous chapter's result. The
chapter's subject enters when that starting point fails. The harness chapter
opens with a ten-line agent loop and asks what happens when the worker
running it dies.

**It follows one case.** Pick one concrete task or system and keep it for the
whole chapter: one pull request, one support ticket, one training run. Each new
mechanism arrives because the case breaks in a new way. A reader who can picture
the case can check every claim against it. A chapter with no case can only be
taken on trust.

**Every rule comes with the failure it prevents.** "Attach a fencing token to
each write" is half of a sentence. The other half is the worker that pauses for
ten seconds, loses its lease, wakes up, and overwrites a newer result. If the
failure cannot be named, the rule is probably not needed.

**It tells the history where history explains the design.** Who met the problem
first, what they built, why that was replaced. Name the system and the year and
cite the primary source. A chapter with no dates and no named systems is a
checklist, and a checklist does not explain why.

**It says what a design costs.** Each mechanism trades something away: latency,
money, generality, a guarantee. Say what, in the same paragraph as the benefit.

**It has one home for each idea.** An idea is explained in full in one chapter.
Other chapters give it a sentence and a cross-reference. Before explaining
idempotency keys, approval binding, version pinning, or release gates again,
find the chapter that owns the idea and point to it.

**It stops when the argument is done.** No closing checklist that restates the
sections and no paragraph announcing the next chapter beyond one sentence.

Five questions test whether a chapter is complete. They are a test, not a
template for headings. What problem is this, and under which constraints? What
is the idea that answers it? How did the field get here? What is given up? How
is it implemented?

## Writing that explains

These habits make technical prose easy to follow. Each is stated with its
reason.

- **One point per paragraph, with its reason.** A paragraph that states three
  facts and explains none gives the reader nothing to hold on to. Words like
  because, so, but, and for example are how a paragraph shows its reasoning. A
  page without them is a list of assertions.
- **Examples.** At least one per section, in the reader's situation: "suppose
  the tests take six minutes and the worker is restarted in minute four".
- **Headings that name the question or the thing.** "What does stop mean?" and
  "Leases and fencing" tell the reader what the section holds. "Separate
  evidence from the decision" is an instruction, and the reader does not yet
  know why they should follow it.
- **The field's own words.** Use the term engineers already use (event sourcing,
  write-ahead log, canary) and define a new one only when no existing word fits.
- **Few numbers in running prose.** About one per hundred words, rounded, on
  one baseline. A paragraph of percentages belongs in a table or a dated block.
  State a ratio in one form: "takes 30 percent less time" or "1.4 times as
  fast", never "30 percent faster" for a cut in time.
- **Introduce a term before using it.** A glossary link is not an introduction.
  Give a one-clause plain gloss the first time a chapter leans on a term this
  reader would not know, and define the chapter's central term first.
- **An even gradient.** Roughly one new idea per paragraph, with the picture
  before the formula. Mark optional depth as skippable.

## What to cut

The patterns below produce text that sounds authoritative and teaches little.
Each comes with an example.

**A list where an explanation should be.** A sentence that names seven things
has explained none of them.

> A compatibility adapter should publish a feature matrix for tool calls,
> structured output, streaming, cancellation, usage data, continuation
> identifiers, and error semantics.

Pick the one or two items the reader needs, say what goes wrong with them, and
leave the rest out or put them in a real table. A list in running prose stays
short, three or four items, and names things the reader already understands or
the next sentences explain.

**A rule with no reason.** Sentences that open with a command (Pin, Bind,
Record, Do not) and move on.

> Bind the decision to a unique call ID and immutable payload hash; make it
> scoped, expiring, and single-use.

Say what happens without it: the reviewer approves a three-file change, the
agent amends the commit while the approval is pending, and an approval tied to
the step now covers a change nobody read.

**Defining by negation.** "X is not Y" tells the reader what to stop thinking
and nothing about what to think.

> "Runs in a container" is not an isolation contract. A worktree is not a
> security boundary.

Say what the thing is and what it protects against. One contrast per section is
emphasis. Ten per chapter is a tic.

**A formula that restates a sentence.** Math earns its place when something is
computed from it or a bound follows from it.

> Admit(a,u,j,r,t) = P(a) ∧ B(a,u,j,t) ∧ O(a,u,j,t) ∧ C(a,u,j,r,t) ∧ E(a,u,j,r,t)

This says "all five conditions must hold" and adds five symbols to remember. A
state written as an eight-letter tuple is the same mistake.

**A table whose cells are lists.** A table is for lookup along two real
dimensions. A two-column table with a label and a comma-separated list is a
bulleted list drawn with borders.

**A coined label.** "Rights-readiness", "effect boundary", "assembly contract".
If the field has no such term, the reader has to learn a word that works only
in this book. Describe the thing in plain words.

**Recaps and signposts.** A closing section that turns each earlier heading
into a checklist question. An opener that lists every section to come. "The
next section shows". "As this chapter has shown".

**The same pitch throughout.** Every sentence the same length and the same
weight, none of them an example, a doubt, or a step back to say what just
happened.

**Filler.** Em dashes, "it should be emphasized that", "truly", "precisely",
"a useful formalization is", a system that "decides to" do something.

`tools/prose-metrics.py` counts several of these per chapter (sentences that
open with a command, sentences with four or more commas, negations, numbers per
hundred words, table rows). It is a way to see where a chapter stands next to
the others. It is not a gate, and a chapter can score well and still explain
nothing.

## Durable text and dated evidence

Most of a chapter should stay true for years. What will not, such as model
names, prices, benchmark scores, product limits, and legal deadlines, lives in a
dated block:

```markdown
::: {.callout-note .dated}
## As of November 2026

...
:::
```

- Keep the explanation outside the block free of snapshot figures, so a monthly
  refresh edits blocks and not arguments.
- Change a block's month only when its claims were checked against their
  sources that month. A relabel with no recheck is a false statement.
- Each chapter's review date is in `app/src/data/review-dates.json`. Move it
  when the chapter was reviewed, for both languages at once.
- `field/YYYY-MM` is the State of the Field page for that month. A new edition
  is a new page. Past editions are never revised.
- A dated fact comes from a page somebody read in that review: the lab's own
  release or pricing page, the regulator's text, the paper, the benchmark's own
  leaderboard. Mark a company's statement about itself as a vendor claim and an
  unreviewed paper as a preprint.

## Sources and code

- Prefer primary sources: papers, proposals, design documents, commit messages,
  author posts. Each chapter closes with **Further reading**, first-hand
  sources first, with full metadata.
- Anchor a version-specific claim to a version, a commit, or a date.
- Cite real source as `symbol, path` (for example `vllm.LLMEngine.step,
  vllm/engine/llm_engine.py`) so a reader can check it.
- Code is a sketch: ten lines that carry the idea. No full functions and no
  exhaustive struct definitions.
- A runnable cell implements the chapter's mechanism, draws the result, and
  asserts it against a closed form or a second method. A cell that prints a
  table the prose already gave is cut.

## Math and figures

- Math is LaTeX: inline `$...$` and display `$$...$$`.
- A figure is a module embedded with a `` ```{figure} `` block (see
  `app/src/figures/README.md`). The build renders it to inline SVG and the
  browser adds controls. A structural diagram with nothing to vary can be
  Graphviz in a `` ```{dot} `` block. The reader does not render Mermaid.
- A figure answers the question its paragraph asks. One figure per mechanism,
  and no figure that repeats a table.
- A figure drawn from measured data takes it from a script under
  `tools/figure-data/` and says where the data come from.
- Check a figure at phone width. Every figure has a Chinese twin with the same
  inputs.

## Two callouts

- **What's contested** (`::: {.callout-important}`). Where the field has not
  settled a question, state the positions and who holds them.
- **Constraint arrow** (`::: {.callout-tip}`). Where a lower layer decides an
  upper layer's choice, name both ends: the serving cost of a token justifies
  training a smaller model for longer, and the harness moves an evaluation
  score.

The structure test expects both in every substantive chapter. Write them as
arguments with evidence, at the place in the chapter where they apply.

Two ideas recur across the book without a callout: the three loops (training,
inference, agentic) as one control structure, and the questions of capability,
cost, and trust that a design has to answer.

## Cross-references

Use labels (`@sec-scaling-laws`, `@fig-...`) and relative links inside the book.
Keep `{#sec-...}` anchors stable, since other chapters and outside links point
at them.

## Two languages

The book has two trees, `en/` and `zh/`. A chapter has the same path and the
same `{#sec-...}` label in both, and each tree is ordered by its `book.yml`.
The tests compare the two for headings, anchors, citations, cross-references,
display math, figures, code fences, and table rows, so an edit lands in both
trees in one commit.

The Chinese chapter is written from the meaning, in the order a Chinese engineer
would explain it. It is not a sentence-by-sentence translation.

- Code, symbols, math, URLs, and author names stay byte for byte.
- Full-width punctuation in Chinese prose: ，。：；？！「」（）. Punctuation
  inside code, formulas, URLs, and English titles is unchanged. No em dash.
- Follow the glossary for terms. An agent is a model wrapped in an execution
  loop (模型套上执行循环).
- No formulaic opening such as "本章介绍". Each chapter starts in its own way.
- Break stacked modifiers into shorter sentences, and vary sentence length.
- Use "不是……而是……" and parallel structures sparingly, for the same reason
  the English avoids defining by negation.
- Plain accurate words, not coined ones. Translate an abstract heading by its
  meaning.
- Cross-references read naturally: "留到 @sec-X 再谈", "@sec-X 会进一步展开".
- Make the point and move on.
