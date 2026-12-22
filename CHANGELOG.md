# Changelog

Every tag has a section here, and the section is the body of the GitHub
release. A tag without one is refused at the pre-push and fails the release
workflow. Write under `Unreleased` as work lands; `lateregate release vX.Y.Z`
turns that into the tag's section, commits, tags and pushes.

A section says what changed for whoever uses the release, not what was
committed: the commit log already holds that.

## Unreleased

## v0.11.25 - 2026-12-22

### Fixed

- **A role you lose is gone at the next renewal of your sign-in.** A session
  kept a role that had been taken away until the person signed in again.
- **A slow or unreachable sign-in service no longer holds up requests.**
  Sign-ins are checked with the keys at hand while it recovers.

## v0.11.24 - 2026-12-11

### Changed

- **Four notes dated December still gave values read on 28 November.**
  They were read again on 11 December. In *The Verification Frontier*,
  GPT-6.2 Sol now leads FrontierMath Erdős with 8 of 68 problems, and
  FrontierMath: Open Problems lists 8 problems solved by AI, where the
  note said 5. The Tier 4 scores, the safetensors release list (*The Model
  as an Artifact*), OpenAI's prices (*Choosing a Model*), and the versions
  of the three safety frameworks (*Law, Regulation, and Policy*) are
  unchanged and now carry the new date.
- Built with Go 1.27.5 and `golang.org/x/net` v0.64.0, which fix six
  advisories that reached the server's code: GO-2026-7037, GO-2026-7038,
  GO-2026-7039, GO-2026-7049, GO-2026-7051, and GO-2026-7052.

### Fixed

- ***Scalable Oversight and Control* called the system that OpenAI's
  models used as a message board a package-registry proxy.** The page it
  cites calls it Artifactory, a package manager service that OpenAI hosts
  internally, and the note now uses the page's words.

## v0.11.23 - 2026-12-10

### Added

- **State of the Field, December 2026.** The page records the field on
  10 December 2026 and covers 29 November to 10 December. It is built
  from the dated notes checked this month: the first open-weight Qwen4
  model, the retirement of Gemini 4 Argon, the releases of the first ten
  days of December, and the H100 rental price. It also lists what the
  November page missed or had wrong, and the thirteen notes that could
  not be checked and why.

### Fixed

- ***Serving, Gateways, and Compute* cited release pages of older
  versions** for the current vLLM, llm-d, and Dynamo releases. The
  sentence now cites each project's own releases.
- ***Programs, Solvers, and Symbolic Scaffolds* said neither Harmonic nor
  ByteDance explained how the answers to the determine-the-value problems
  of IMO 2025 entered their Lean statements.** Both papers do: people
  translated the problems, and a language model first generated candidate
  answers.
- **Three sentences in notes already dated December were tightened** after
  a second read of the ones a first checker had doubts about: a
  settlement-payment date now past (*Data Rights and Compliance Economics*), a
  financing year its source does not show (*The AI Value Chain*), and a
  release month with no source (*Choosing a Model*).

## v0.11.22 - 2026-12-10

### Changed

- **The December check is complete: Parts XI and XII.** Fifteen more
  chapters were read against their sources on 10 December 2026, and
  fourteen have all their dated notes at December. They give the current
  releases (vLLM v0.35.0 of 8 December, SGLang v1.0.0 of 4 December, TRL
  v1.20.0 of 9 December, and the agent frameworks, document parsers, and
  vector stores named in *Agents, Frameworks, and Sandboxes* and
  *Retrieval and Document Intelligence*) and the current prices and
  lists: getdeploying's H100 median of USD 3.81 across 52 providers for
  the week of 7 December, Modal's H100 at USD 0.001192 per second, the
  models OpenAI lists for Flex, Anthropic's fast mode, Google's
  deprecation of Gemini 4 Argon on 1 December, FOCUS 1.5 as published,
  and Artificial Analysis's cost and tokens per task for four models.
  *The Model Landscape* and *Choosing a Model* add Alibaba's first
  open-weight Qwen4 model and Meta's Muse Spark Open.
- **One note in *The AI Value Chain* keeps November.**
  Its figures come from a prospectus on a site that refuses automated
  reading.

### Fixed

- ***The Model Landscape* and *Choosing a Model* gave 30 September 2026
  for Mistral Large 4.** Mistral announced it on 6 October as a public
  preview, and its weights followed in late October. The November State
  of the Field page has the same date and, as a past edition, is not
  revised.
- **Seven smaller dates, names, and lists were wrong in the same two parts.**
  MiniMax announced M3.1 Flash on 19 October, not 17 October. GLM-5.3 was
  released on 14 August, where *Choosing a Model* said late August. xAI's
  model list includes Grok 4.5, which the chapter left out. Envoy AI
  Gateway was renamed Agent Router with v1.2.0 on 7 October, not in
  September, and Cohere labels one reranker, not the series, previous
  generation (*Wiring the Application Stack*). FOCUS 1.4 speaks of
  consumption currency, not virtual currency, and OpenAI lists Flex for
  more than the four models named (*Compute Markets and Unit Economics*).

## v0.11.21 - 2026-12-10

### Changed

- **The December check reached Parts VIII and IX.** Eight more chapters
  have all their dated notes at December, among them *The Compute
  Frontier* and *Scalable Oversight and Control*. *Law, Regulation, and
  Policy* gives Meta's framework under its new name: version 2.1 of
  2 October 2026 renamed it the Meta Superintelligence Scaling Framework.
- **Eleven notes in these two parts keep their earlier month**, because a
  source refused automated reading or could not be read: one in *Making
  the Silicon*, five in *Powering It*, four in *Law, Regulation, and
  Policy*, and one in *Confidential Inference*.

### Fixed

- ***Scalable Oversight and Control* overstated a red-team result.** The
  UK AI Security Institute found vulnerabilities in every version it
  tested of Anthropic's monitor, and several vulnerabilities in Google
  DeepMind's. The chapter had said every version of both.
- ***The Compute Frontier* said MLCommons lists the Vera Rubin NVL72
  inference entries as preview** and that an available-system result was
  still owed. The v6.1 results repository holds a preview and an available
  system description for both submitters. The note now says that.

## v0.11.20 - 2026-12-10

### Changed

- **The December check of dated notes has begun.** Every sentence of an
  "As of" note is read again at its source, and a note's month moves to
  December only when all of it was checked. First, on 10 December 2026:
  the notes of thirty-two chapters in Parts I to VII and X. In
  twenty-seven nothing had changed. *Benchmarks as Measurement Contracts*
  now gives the GAIA leaderboard as it stood that day (61 entries, the top
  score of 94.35 percent shared by two) and Epoch AI's GPQA Diamond
  ranking as read that day. *Structured and Long-Context Inference* adds
  that MiniMax's model card now points to a newer model, and *Training
  Models to Reason* adds verl v0.10.0 of 3 December. One note in *The
  Verification Frontier* stays dated November, because one of its sources
  could not be read.

### Fixed

- ***Multi-Agent Systems* quoted METR inexactly.** METR writes that one
  of the agents it delegated analysis to, GPT-5.6 Sol, "would often
  uncritically adopt the perspective of the agent in the transcript it was
  reviewing." The chapter had shortened the quotation and applied it to
  all the agents.
- ***Training Agents to Act* called two figures from labs' technical
  reports the largest.** No source ranks them. The note now says only that
  the two reports count different things.

## v0.11.19 - 2026-12-09

### Changed

- **The Chinese edition says 推断 for inference throughout**, as its part
  and chapter titles do, and keeps 推理 for reasoning. Fifteen chapters,
  three summaries and part pages, two figures, and three glossary
  definitions had said 推理服务, 推理引擎, or a similar compound.

### Fixed

- **The README counted 94 chapters.** The book has 93 since *Operating
  Contracts* was merged.

## v0.11.18 - 2026-12-08

### Changed

- **The Chinese reference notes use the same three words.** Eleven
  notes and summaries on the References and Further reading lists said
  裁判 or 坐席 where the chapters now say 评判者 and 客服人员.

## v0.11.17 - 2026-12-08

### Changed

- **The Chinese edition uses one word each for three more terms.** A
  model judge is 评判者, an open-weight model is 开放权重, and a support
  agent is 客服人员. Seven chapters, two summaries, and three figures had
  used another word.

## v0.11.16 - 2026-12-08

### Fixed

- **Two summaries claimed more than their chapters hold.** The summary of
  Part XII described cost reservation, unknown states, and incidents in
  the terms of the chapter that was merged away, and the summary of Part X
  named a record the verification chapter does not describe. Both now
  follow the chapters. The introduction to Part X restates the chapter's
  sentence on how fast the task suite was saturated.

## v0.11.15 - 2026-12-08

### Changed

- ***Operating Contracts* is merged into the chapters that own its
  ideas**, and its address redirects to *Reliability for Nondeterministic
  Systems*, which already held objectives, error budgets, and incidents.
  Five short passages moved first: tenant boundaries that are tested one
  at a time and under contention (*Security and Authorization*), an
  error-budget policy with a middle state and what an incident must
  preserve (*Reliability for Nondeterministic Systems*), charges that match
  no request (*Compute Markets and Unit Economics*), a policy change
  released like any other (*The Deployment Lifecycle*), and who approves a
  standing rule after an emergency override (*Operational Evaluation and
  Governance*). The book now has 93 chapters, and each follows a running
  case.

## v0.11.14 - 2026-12-08

### Changed

- **Part introductions and summaries match the rewritten chapters.**
  Thirty-eight pages in the two languages, the preface among them, said
  that a chapter covers something it no longer covers, or used a name the
  chapters dropped. Those sentences were corrected. The introduction and
  summary of Part XII no longer describe its chapters as a set of
  contracts.

## v0.11.13 - 2026-12-08

### Fixed

- **The References page listed forty-nine works two or three times.**
  Chapters cited the same work under different keys. Each work is now
  cited under one key and listed once.

## v0.11.12 - 2026-12-08

### Changed

- **The Chinese edition uses one word for the help desk.** Eleven chapters
  said 客服系统 or 客服台 where the others say 帮助台. All now say 帮助台.
- ***Runtime Safety* points to *Factuality, Grounding, and Evidence*** for
  the trade between coverage and risk and for what calibration changes in
  it.

## v0.11.11 - 2026-12-08

### Changed

- **Nine more chapters are rewritten** in English and Chinese, each around
  one running case. For the help desk: *Edge and On-Device Deployment*,
  *The Production Data Engine*, *Evaluating Agents and Capabilities*,
  *Operational Evaluation and Governance*, and *The Agent Economy*. The
  four chapters of Part 0 share a new case, a coding assistant asked to
  fix one failing test in a small Go repository: *The Whole Stack in One
  Pass*, *A Field Map and How to Read This Book*, *Borrowed Ideas*, and
  *The Infrastructure Before This One*.
- **The nine were read for repeats and cut before release.** Where one of
  them explained what another chapter explains, it gives the idea in one
  clause and points there. *Verifiers and Process Supervision* now points
  to *The Verification Frontier* for the review work that cheaper
  generation creates, and the introduction to Part 0 describes its four
  chapters as they are now. *A Field Map and How to Read This Book* no
  longer has the figure that fitted two curves to loss against compute.
  The *Scaling Laws* chapter fits the same Chinchilla runs. *Evaluating
  Agents and Capabilities* no longer repeats the note on Terminal-Bench 4.1
  that *Benchmarks as Measurement Contracts* gives.
- **Dated notes were checked on 6 December 2026** in *The Agent Economy*,
  *Edge and On-Device Deployment*, *The Whole Stack in One Pass*, and *The
  Infrastructure Before This One*. They now give the Web Bot Auth working
  group's draft of 29 October, the payment minimums in Stripe's
  documentation, LiteRT-LM v0.20.1 of 3 December, the devices Apple lists
  for its AFM Core Advanced model, Gemma 4's parameter counts, and what
  Chrome's Prompt API requires. *The Whole Stack in One Pass* gains a
  dated note on Llama 4 and DeepSeek-V4, and *The Infrastructure Before
  This One* gains one on two generative recommenders. The December note on
  runtimes in *Edge and On-Device Deployment* replaces its notes of
  September and November.
- **Entries on the References page changed.** The Harness-Bench entry has
  the title and the thirteen authors of the paper's current version, and
  the entry for the individual Web Bot Auth draft says that the working
  group's draft replaced it. Three links were updated: Levine's essay on
  agentic commerce, the Gemma 4 model card, and ONNX Runtime GenAI, whose
  entry now links to the project's documentation.

### Fixed

- **Four statements in *The Agent Economy* said more than the pages they
  cited.** Each now follows its source. ACP's page says an agent's
  application can offer purchases without being the merchant of record,
  where the chapter said ACP keeps the merchant as the system of record.
  UCP's page lists payment handlers, where the chapter said payment-token
  exchange. The x402 repository states no protocol version, where the
  chapter described a typical version 2 exchange. And the announcement of
  MPP does not mention the 402 status. Stripe's documentation does, and
  the chapter now cites it.
- ***Evaluating Agents and Capabilities* said ToolBench isolates planning,
  API retrieval, and API calling.** Its paper presents a dataset for
  training tool use, with a retriever. The sentence now names API-Bank
  alone.

## v0.11.10 - 2026-12-06

### Changed

- **Eight more chapters are rewritten** in English and Chinese, each around
  one running case. For the help desk: *Human Interfaces and Oversight
  Loops*, *Factuality, Grounding, and Evidence*, and *Adoption and
  Productivity*. For the agent that fixes a flaky test: *Evaluation and
  Observability*. For Llama 3: *Wiring the Training Stack*, which also
  follows the reinforcement learning run of *Training Agents to Act*.
  *Programs, Solvers, and Symbolic Scaffolds* keeps the quoting assistant
  of *Eliciting Reasoning*. With a case of their own: *Personalization
  Memory* and *The Verification Frontier*.
- **The eight were tightened and cut for repeats before release.** Where
  one of them explained what another chapter explains, it gives the idea
  in one clause and points there. Three chapters released earlier changed
  with them: *Retrieval and Document Intelligence* points to *Factuality,
  Grounding, and Evidence* for citation precision and recall, *The
  Deployment Lifecycle* points to *Statistical Reliability as a Decision
  Contract* for its offline comparison, and *The Capability Horizon and
  Its Measurement* gives METR's developer trial in one sentence.
- **Dated notes were checked again on 6 December 2026** in *Wiring the
  Training Stack*, *Adoption and Productivity*, *Evaluation and
  Observability*, and *The Verification Frontier*. They now give the
  current releases of the training toolkits, the Census Bureau's cycle for
  2 to 15 November, METR's research note of 30 November, the statement of
  21 November by the Lean FRO and the Mathlib Initiative on Alpöge's
  proof, the Clay Mathematics Institute's update of 4 December, and the
  shutdown of OpenAI's hosted Evals platform on 30 November.
  *Personalization Memory* gains a dated note on deleting a memory.
- **Three entries on the References page changed.** METR's post of
  February 2026 on its experiment design names its five authors, the
  ClickHouse announcement about Langfuse has its own title, and Anthropic's
  prospectus gives the date on the document and the date it was filed.

### Fixed

- ***Wiring the Training Stack* showed a prime-rl run file with a key
  prime-rl does not have.** `max_off_policy_steps` is replaced by
  `max_staleness` and `strict_staleness`, and `group_size` sits in its
  own table. By default prime-rl masks stale tokens and keeps the run; it
  drops the whole run only in strict mode. The dated note said prime-rl
  uses vLLM's weight-transfer API, where vLLM's post says the prime-rl
  team validated it on a 16-node run.
- ***Evaluation and Observability* misstated two sources.** Langfuse
  Cloud's free Hobby plan includes 50,000 units, not 100,000. Neither
  cited page gives 31 October 2026 as the day OpenAI's hosted Evals became
  read-only, and that date is removed.
- ***Adoption and Productivity* misstated five sources.** METR's
  follow-up did assign tasks at random, and METR judged its estimates
  unreliable; the chapter had said no randomized trial had been published
  since early 2025. The Census Bureau asks about 200,000 businesses in
  each two-week cycle, from a sample of about 1.2 million. And Anthropic's
  study says agents in interactive sessions worked six times as many hours
  as the people directing them, not that agent hours outnumbered employees
  six to one. The St. Louis Fed's figure counts adults who use generative
  AI, not AI, and Anthropic's interview study covers 58 U.S. companies
  that are its customers, which the chapter had called enterprise
  customers.
- ***The Verification Frontier* said Anthropic's formal-math repository
  runs Comparator and the nanoda kernel on each project.** Its continuous
  integration runs them on the projects it submits to the Palomar
  registry. The days on which two of its projects were added are removed,
  since the repository's page does not state them.

## v0.11.9 - 2026-12-06

### Changed

- **Ten more chapters are rewritten** in English and Chinese, each around
  one running case. For the help desk: *Wiring the Application Stack*,
  *The Tooling Ecosystem*, and *Model Judges and Preference Rankings*. For
  the agent that fixes a flaky test: *Multi-Agent Systems*. For Llama 3:
  *Orchestration and Data Infrastructure*. Two continue an earlier
  chapter's case: *Reasoning Data and Distillation* keeps the team that
  trains a 7B model in *Training Models to Reason*, and *Inference-Time
  Scaling* the quoting assistant of *Eliciting Reasoning*. With a case of
  their own: *The Capability Horizon and Its Measurement*, *Beyond Text*,
  and *Confidential Inference*.
- **The ten were tightened and cut for repeats before release.** Where one
  of them explained what another chapter explains, it gives the idea in
  one clause and points there. Six chapters released earlier now point to
  the new ones: *The Machine That Breaks at Scale*, *Verifiers and Process
  Supervision*, *Training Models to Reason*, *Where Learning Hits Limits*,
  *Serving, Gateways, and Compute*, and *The Model as an Artifact*.
- **Dated notes were checked again on 6 December 2026.** The "As of"
  sections of *The Capability Horizon and Its Measurement* and
  *Inference-Time Scaling* are now dated December. The first now says
  that ARC Prize 2026 has finished and names the entry that won its Kaggle
  competition. The second says that Z.ai's documentation gives a Model
  API for GLM-5.4. On the References page, five links were updated
  to the pages' current addresses. The entry for Gemini 3 Deep Think now
  cites Google's announcement of 12 February 2026, and the entry for
  Google's Private AI Compute brief gives the title and summary of its
  September 2026 version.

### Fixed

- ***The Capability Horizon and Its Measurement* had five statements
  wrong or out of date.** The ARC-AGI-3 leaderboard shows USD 29.5K for
  GPT-6.2 Astra's run, not 24.2K, and USD 6.6K for GPT-6.2 Sol's, not
  5.5K. On ARC-AGI-2, the chapter said Gemini 4 Carbon followed the leader
  at 94.2 percent, and GPT-6 Astra's 95.0 percent ranks above it. METR's
  TH2 suite has several score thresholds on many of its tasks, not on
  each. And METR revised its note on OpenAI's pretraining loss on 30
  November 2026: the loss has fallen several times as fast since early
  2026, roughly 4 to 10 depending on the fit, where the chapter had about
  seven.
- ***Inference-Time Scaling* had three statements wrong.** It said
  OverThink reported slowdowns of up to 18 times on FreshQA and 46 times
  on SQuAD. The current version of the paper reports increases in
  reasoning tokens, 13 times on FreshQA and 46 times on SQuAD. It said
  OpenAI's effort values run from `none` to `max`, where the values
  offered depend on the model. And it gave GPT-6 Astra's cost per task as
  about 40 percent of Claude Fable 5.1's, where the two prices it cites,
  USD 3.26 and USD 7.63, give 43 percent.

## v0.11.8 - 2026-12-06

### Changed

- **Thirteen more chapters are rewritten** in English and Chinese, each
  around one running case. For the help desk: *Human Evaluation as a
  Measurement Protocol*, *The Model Landscape*, *Training and Fine-tuning
  in Practice*, and *Privacy, Provenance, and Unlearning*. For the agent
  that fixes a flaky test: *Training Agents to Act* and *Computer Use*. For
  Llama 3: *The Machine That Breaks at Scale*. For the consultancy:
  *Synthetic Data and Self-Improvement*. Two continue an earlier chapter's
  case: *Powering It* keeps the rack order of *The Compute Frontier*, and
  *Verifiers and Process Supervision* the quoting assistant of *Eliciting
  Reasoning*. With a case of their own: *Training Models to Reason*, *Where
  Learning Hits Limits*, and *Scalable Oversight and Control*.
- **The thirteen were tightened and cut for repeats before release.** Where
  one of them explained what another chapter explains, it gives the idea in
  one clause and points there. Four chapters released earlier now point to
  the new ones: *Choosing a Model*, *Mechanistic Interpretability*,
  *Compilers and Kernels*, and *Law, Regulation, and Policy*. *Supervised
  Fine-Tuning and PEFT* gains a sentence on DoRA, a variant of LoRA.
- **Two repeats went to the chapters that own them.** *Where Learning Hits
  Limits* no longer has the pass@k formulas and the runnable cell that
  showed how training that only sharpens a model helps at one sample and
  hurts at many. *Training Models to Reason* draws that result in a
  figure. *Verifiers and Process Supervision* no longer has the paragraph
  on the Dafny results, which *Verifiable Rewards and Reasoning Transfer*
  gives.

### Fixed

- ***Verifiers and Process Supervision* misstated two papers.** It said
  the developers' own experts graded DeepSeekMath-V2's contest results.
  The preprint says mathematical experts graded them. It also said
  DeepSeek-R1's authors observed reward hacking in large-scale
  reinforcement learning. The paper names reward hacking as a risk at
  that scale.
- ***Privacy, Provenance, and Unlearning* misstated two more.** It said
  SynthID-Text's evaluation on about twenty million Gemini responses
  measured detection and quality. That live test assessed user feedback
  and whether text quality was preserved. It also said TOFU's baselines
  did not jointly achieve effective forgetting and retention. The paper
  reports that none of its baselines showed effective unlearning.

## v0.11.7 - 2026-12-06

### Changed

- **Fifteen more chapters are rewritten** in English and Chinese, each
  around one running case. For the help desk: *Compute Markets and Unit
  Economics*, *The AI Value Chain*, *Choosing a Model*, *Statistical
  Reliability as a Decision Contract*, and *Retrieval and Document
  Intelligence*. For Llama 3: *Accelerators and Networking* and *Compilers
  and Kernels*. For the consultancy: *Safety Tuning and Instruction
  Hierarchy*. For the agent that fixes a flaky test: *Context Engineering*
  and *Adversarial Robustness and Red-Teaming*. Three continue the case of
  the chapter before them: *Embeddings and Representation Learning* keeps
  the on-call assistant of *RAG and Retrieval*, *Structured Reasoning as
  Search* the quoting assistant of *Eliciting Reasoning*, and *Making the
  Silicon* the rack order of *The Compute Frontier*. With a case of their
  own: *Speech and Realtime Voice* and *Mechanistic Interpretability*.
- **The fifteen were tightened and cut for repeats before release.** Where
  one of them explained what another chapter explains, it gives the idea in
  one clause and points there. Six chapters rewritten earlier now point to
  the new ones for ideas those own.
- ***Compute Markets and Unit Economics* carries getdeploying's H100
  rental index for the week of 30 November 2026**: a median of USD 3.80
  per GPU-hour across 50 providers, up 27 percent over 12 months. It had
  the figures for the week of 23 November, USD 3.93 across 48 providers.

### Fixed

- **Two passages that the cuts of v0.11.6 left short of a fact are
  repaired, and eight more are reworded.** *Beyond Dense Transformers* has
  back the 16 GB of weights and the KV pool of about 56 GB that two later
  sections use. *Training at Scale* gives the 54 days over which Meta
  recorded 419 interruptions.
- **Two statements on cost say what their sources say.** *Operating
  Contracts* said FOCUS's virtual-currency fields can record the purchase
  and consumption of tokens. Version 1.4 lists use cases for recording
  virtual currency, and showing a model's token consumption is the stated
  scope of version 1.5. *Compute Markets and Unit Economics* attributed
  Alphabet's US$3.9 billion cut in 2023 depreciation to servers alone. It
  came from longer lives for servers and for some network equipment.
- ***Embeddings and Representation Learning* restated four papers more
  strongly than they read.** Ethayarajh reports an almost perfect average
  cosine similarity in GPT-2's last layer, not a value close to 0.99.
  Poole and colleagues show that such bounds carry high bias or high
  variance. In MMTEB, models with billions of parameters led on some
  language subsets and task categories, and BEIR found dense retrievers
  often underperforming other approaches outside their training domain,
  with BM25 a robust baseline.
- **Three dated statements in *Choosing a Model* are corrected.** A
  sentence said GPT-5.6 Sol had left OpenAI's price table and was on
  promotional pricing until 30 November 2026. The pricing page did not
  support it, and it is removed. Amazon Bedrock lists Z.ai's GLM 5.4, not
  5.3. Anthropic's deprecations page says it gives at least 60 days'
  notice before retiring a model, which the chapter had called a
  commitment.
- ***Retrieval and Document Intelligence* listed Voyage's rerank-3 as in
  preview.** Voyage's documentation now recommends rerank-3 and lists
  rerank-2.5 as an older model.

## v0.11.6 - 2026-12-06

### Changed

- **Repeats between chapters are cut in thirty-five rewritten chapters.**
  Where a chapter explained again what another chapter explains, it now
  gives the idea in one clause and points there. Most facts that one
  chapter stated three or more times are now stated once or twice, and
  openings that retold a running case are shorter. Together the chapters
  lost 1,768 of 97,543 words of prose.

## v0.11.5 - 2026-12-06

### Changed

- **Eleven more chapters are rewritten** in English and Chinese, each
  around one running case. For the help desk: *The Model as an Artifact*,
  *Benchmarks as Measurement Contracts*, and *Serving, Gateways, and
  Compute*. For Llama 3: *Frameworks and Automatic Differentiation*,
  *Beyond Dense Transformers*, and *Mid-Training*. For the consultancy:
  *Verifiable Rewards and Reasoning Transfer*. For the agent that fixes a
  flaky test: *Runtime Safety*. With a case of their own: *Eliciting
  Reasoning*, *Multimodal Models*, and *RAG and Retrieval*.
- **The reader changelog's entry for this week is a third of its length.**
  It lists the rewritten chapters by the case they share and gives each
  correction in a few sentences, where it had retold every chapter.
- **Thirty-six rewritten chapters are tightened.** Long paragraphs are
  split: paragraphs over 150 words went from 57 to 1. Sentences that
  repeated a figure caption, a table, or an earlier section are cut, and in
  some places where two chapters explained the same thing, one now points
  to the other.

### Fixed

- **Two statements on model files say what their sources say.** The
  chapter on model artifacts said Trail of Bits' audit of safetensors found
  no critical path to arbitrary code execution. The report lists no
  high-severity finding, and its one code-execution finding was in the
  script that converts pickle files, answered with a warning. The chapter
  also said the Transformers documentation advises reviewing custom code
  and pinning a full commit hash. The page advises care and loading from a
  specific revision.
- **The agent in *Agent Architectures* has six tools throughout.** One
  sentence still said five.
- **One number in Eliciting Reasoning is recomputed.** Sixty-five
  independent chains that are each right 55 percent of the time vote the
  right answer in 79 percent of the time. The chapter said 80.

## v0.11.4 - 2026-12-06

### Changed

- **Fourteen more chapters are rewritten** in English and Chinese under the
  same conventions. Chapters that share a case are listed together.
  - Four Foundations chapters follow Meta's Llama 3. *Data Curation* takes
    its 15.6-trillion-token corpus through extraction, deduplication,
    quality filters, and the mix, with stage numbers from FineWeb, DCLM,
    and RefinedWeb because Meta published none. *Tokenization* follows the
    move from Llama 2's 32,000 SentencePiece pieces to 128,256 ids.
    *Transformer Architecture* follows Llama 3.1 8B from token ids to the
    17 GB of keys and values a 128,000-token request keeps, against 67 GB
    with the attention layout of 2017. *Training at Scale* lays the 405B
    model over 16,384 H100s as a mesh of tensor, pipeline, and data
    parallelism.
  - Two Adaptation chapters follow a 40-person consultancy that turns an 8B
    open-weight model into its engineers' assistant. *Supervised
    Fine-Tuning and PEFT* trains it on 6,000 demonstrations, where a
    rank-16 adapter of 84 MB matches a full fine-tune. *Behavior
    Specifications and Preference Data* covers the one hard rule of its
    specification and the 30,000 pairs its engineers mark.
  - Three Inference chapters continue the coding assistant. *Quantization
    and Kernels* moves it to a 70-billion-parameter model on two H100s and
    tests each precision step against what the kernel delivers.
    *Structured and Long-Context Inference* adds an agent mode whose turn
    must end in a JSON edit that parses, read from a 120,000-token session
    whose cache crowds one H100. *Serving Multimodal Models* lets it accept
    screenshots, about 2,700 positions each, and then serves an image
    generator within a one-second target.
  - Two chapters continue the agent that fixes a flaky test. *Memory
    Systems* takes it through a lost reply to its comment, a checkout that
    has to be rewound, and a lesson a later run reads. *Security and
    Authorization* runs it on a developer's personal token over three
    repositories, where a comment on a public issue makes it post private
    settings, and then narrows it to a one-repository, one-hour token.
  - *Law, Regulation, and Policy* follows one resume screener that a German
    HR-software company sells in the European Union and in Colorado: which
    kind of source each rule is, the AI Act's parallel classifications, how
    roles move along the value chain, and how a provision becomes evidence.
  - *The Compute Frontier* follows one decode step and one prefill step of
    a 64-billion-parameter model across four, eight, and sixteen H100s and
    then a GB300 rack, and names the term that sets the step time at each
    change: memory bandwidth, arithmetic, or the startup delay of a network.
  - *Diffusion Language Models* asks whether a code-completion team should
    switch to a diffusion sibling of its model, with a translation toy that
    measures what parallel reveals break.

### Fixed

- **A contract can reallocate a provider's duties in one case.** The law
  chapter said a contract cannot erase a statutory role. Under Article
  25(1)(a) of the AI Act a contract may allocate the obligations otherwise
  for a rebrand, and not for a substantial modification.
- **Three dated notes in Memory Systems say what their sources say.**
  Restate is no longer listed under a source that does not mention it. Claude
  Code's checkpoints leave untracked a file changed only by shell commands,
  edits by most subagents, and files it never edited. The sentence on
  Cursor's checkpoints is removed, because its source now redirects to
  another product's documentation.
- **Two statements about Llama 3 name the right model.** The 128K context
  window and its six-stage extension are what the report states for the 405B
  model, and the chapters on architecture and long context now say so.
- **The behavior-specification chapter names the Model Spec version it
  describes.** It presented OpenAI's December 2025 Model Spec as current.
  The version current in November 2026 is dated 29 October 2026, and a
  dated note now names it. The chapter also said Anthropic uses its
  constitution to generate synthetic training data. The page says Claude
  itself does.
- **Two statements in the security chapter match their sources.** Invariant
  Labs' proof of concept of May 2025 is no longer described as using a
  personal access token. The post says the GitHub server was connected to
  the user's account. Okta's post on agents is from March 2026, and Okta
  now calls the product generally available.
- **A serving result carries its conditions.** The multimodal serving
  chapter said vLLM's encoder separation gave about 2 to 2.5 times the
  goodput. The post reports that for prompts of about 2,000 text tokens.
  With about 400 text tokens, goodput rose from 23 to 24 requests a second
  at one image per request and from 6 to 12 at four.

## v0.11.3 - 2026-12-06

### Changed

- **Eleven more chapters are rewritten** in English and Chinese under the new
  conventions. Each follows one case from start to finish, and an idea that
  another chapter explains gets a sentence and a pointer.
  - *The Serving Problem* serves one coding assistant from one H100: where a
    request's time goes, how many requests share a weight read and fit in
    memory, why a long prompt stalls every stream beside it, and how much one
    device carries.
  - *Direct Preference Optimization and Its Variants* trains on a
    consultancy's 30,000 marked response pairs: what the margin measures, what
    IPO, KTO, ORPO, and SimPO each change, what the frozen reference costs,
    and what a fixed set of pairs cannot teach.
  - *The Deployment Lifecycle* moves the help desk's drafting system to a new
    model, prompt, and index through a dark launch, shadow traffic, and canary
    stages, with the way back for each thing the release touched and the
    changes a provider makes without a release.
  - *Data Rights and Compliance Economics* prices three sources of training
    data for the help desk's triage model: customers' tickets, a licensed
    forum archive, and crawled public pages.
  - *Memory and Scheduling* continues the coding assistant: its cache in
    blocks, a shared prefix, what happens when the pool runs out, chunked
    prefill, and when moving a cache to another GPU pays for itself.
  - *Agent Architectures* follows the loop of the agent that fixes a flaky
    test: what the model decides on each turn, when a plan helps and when it
    has aged, and what form an action takes.
  - *RLHF and Reward Modeling* follows the consultancy's reward model through
    a PPO run whose reward keeps rising after the responses have started to
    get worse.
  - *Diffusion and Flow Matching* follows one image generator that makes 100
    network calls per image and has to get under 25.
  - *Faster Decoding* continues the coding assistant: a 1B draft model
    guesses four tokens a cycle, code replies arrive 1.7 times as fast in the
    evening, and drafting is switched off at the morning peak.
  - *Reliability for Nondeterministic Systems* follows the help desk through
    three days in which drafts arrive on time and promise a retailer's old
    refund terms: what counts as a good draft, labels that arrive late, burn
    rates, retries, fallbacks, and a quality incident.
  - *Scaling Laws and Compute Allocation* follows how Meta sized Llama 3 405B
    from small runs, and why it trained the 8B model far past the point the
    fit prescribes.
- **The Third Circuit's September 2026 decision in *Thomson Reuters v. Ross***
  is now in the data-rights chapter, beside the district court opinion it
  affirmed.

### Fixed

- **The agent of The Harness can change code.** The chapter and the two that
  share its task listed five tools, none of which writes a file. The list now
  includes `edit_file`, which changes files in the run's own checkout.
- **Three statements about serving software say what the release notes say.**
  NVIDIA Dynamo targeted the removal of its KV Block Manager for v1.7.0, and
  v1.0.0 falls back to aggregated mode. AMD's NVMe pool matched a DRAM pool
  within 1 percent only with a DRAM write buffer in front.
- **The reliability chapter cites the SRE book's overload chapter for what
  it says.** The old text credited it with two statements it does not make,
  on work that will miss its deadline and on testing degraded modes. It is
  now cited for accepting only the requests a service can process and
  rejecting the rest quickly. The incident roles are the three the SRE
  Workbook names.
- **Three Chinese reference summaries match their English twins.** The
  summaries of Lovelace et al., Brill, and Michaud et al. claimed more than
  the papers do. Lovelace et al. is now listed as a COLM 2026 paper, and the
  SRE Workbook's alerting chapter under its own authors.
- **Two reference summaries say what their sources say.** Anthropic's
  deprecations page states a notice period of at least 60 days and does not
  call it a commitment, and the KTO paper is listed under its full title.
## v0.11.2 - 2026-11-28

### Fixed

- **Bookmarks save and page views are counted again.** The server expected
  capitalized field names in those two requests and rejected the lowercase
  ones the reader sends, so every bookmark and every page view failed.

## v0.11.1 - 2026-11-28

### Changed

- **Agents, Frameworks, and Sandboxes is rewritten** in English and Chinese as
  the second chapter under the new conventions. It keeps the running task of
  The Harness and follows a team that has to choose a framework, connect tools
  through the Model Context Protocol, and decide where a repository's code
  runs, with two new diagrams. Ideas that another chapter explains now get a
  sentence and a pointer.

### Fixed

- **OpenAI's hosted Codex is described as its documentation stands.** The
  two-phase design is the one OpenAI now calls Codex Cloud (Legacy), and the
  current design is described beside it.
- **Two claims in the same chapter say what their sources say:** which branch
  GitHub Copilot's cloud agent can push to and when workflows run on its
  changes, and where cache reuse drops in a sample of Copilot traces.

## v0.11.0 - 2026-11-28

### Added

- **State of the Field, November 2026.** A new page records where models,
  methods, measurement, mathematics, serving, compute, power, safety, and law
  stood on 28 November 2026. It covers the two months since the September page,
  which is unchanged, and each section opens with what changed since then.

### Changed

- **Dated evidence is current to 28 November 2026.** The "As of" blocks in 46
  chapters were rechecked against their sources in both languages: model
  lineups and prices, benchmark and time-horizon results, the mathematics
  claims released as Lean code, serving engines and price tiers, accelerators,
  export rules and power, safety ratings and evaluation incidents, law, and
  market and adoption figures. A block reads "As of November 2026" only where
  its claims were checked again, and a sentence whose source could not be
  reached stays under its September date (12 blocks in 10 chapters). Every
  changed fact was read at its source a second time by a separate checker.
- **The Harness is rewritten** in English and Chinese around one running task,
  with the reasons for each mechanism and the history behind it.
- **The model tables and routing example in Choosing a Model name current
  models,** the benchmark headroom figure uses November leaderboard data, and
  twelve source summaries on the References page are up to date.
- **`CONVENTIONS.md` is rewritten.** It now says what a chapter does, which
  patterns to cut, and how dated evidence is kept. `tools/prose-metrics.py`
  compares chapters on those patterns.
- The preface no longer carries the note about the author's own products as
  worked examples, because no chapter uses them.
- The Chinese edition uses one term for fencing token in the chapters and the
  two figures that had three.

### Fixed

- Compute Markets and Unit Economics said the newest price-trend analysis from
  Epoch AI dated from March 2025; one from 22 September 2026 is now reported.
- Choosing a Model called DeepSeek's V4-Pro a preview; it has been generally
  available since 13 August 2026.
- The Harness attributed a 27.67 percent merge-conflict rate to more than
  142,000 agent pull requests; the rate is for the 107,000 that could be
  replayed.

## v0.10.12 - 2026-11-15

### Changed

- Built with Go 1.27.4, which fixes GO-2026-6859.

- **The manifest comments say telemetry export is off.** The Dash0 collector
  is retired and no manifest sets `OTEL_EXPORTER_OTLP_ENDPOINT`.

## v0.10.11 - 2026-10-21

### Fixed

- **Built with Go 1.27.3,** which fixes GO-2026-6809, a flaw in the
  standard library's certificate verification that this code can reach.

## v0.10.10 - 2026-10-20

- The book's text is licensed CC BY-NC-SA 4.0, where it was CC BY-NC-ND 4.0:
  an adapted version may now be shared, non-commercially and under the same
  license. The code that builds and serves the site is MIT. Every page names
  the new license.
- OpenTelemetry Go v1.46.0, with the log modules at v0.22.0, the slog bridge at
  v0.20.1 and otelhttp at v0.71.0, past GO-2026-6615 and GO-2026-6505, and
  `latere.ai/x/pkg` v0.90.2. pkg v0.90.2 names the service resource with
  semantic conventions v1.43.0, the schema of this SDK; with an older schema
  the two conflict when merged and the book server disables telemetry export at start.
- With `OTEL_EXPORTER_OTLP_ENDPOINT` set, the book server also exports the
  Go runtime's metrics: memory, goroutines, GOGC, GOMAXPROCS and scheduling
  latency, as `go.memory.*`, `go.goroutine.count`, `go.config.gogc`,
  `go.processor.limit` and `go.schedule.duration`, through
  `latere.ai/x/pkg` v0.106.0.

### Security

- Built with Go 1.27.2 and golang.org/x/net v0.60.0, which fix GO-2026-6611, GO-2026-6612, GO-2026-6613 and GO-2026-6617.

## v0.10.9 - 2026-09-26

### Fixed

- The last moment of a release no longer fails a request. The old server
  keeps answering for five seconds after it is told to stop, until the
  ingress has stopped sending it traffic; before, requests in that second
  could get a 502.

## v0.10.8 - 2026-09-26

### Fixed

- A release no longer takes the book offline. The new server starts and
  becomes ready before the old one stops; before, each release left about
  25 seconds in which every page answered 503.

## v0.10.7 - 2026-09-26

### Changed

- robots.txt, the sitemap and the llms.txt files may now be cached for up
  to five minutes, so a change to them reaches crawlers and agents within
  minutes of a release, and the large llms-full.txt is answered from the
  edge on repeated fetches.

## v0.10.6 - 2026-09-26

### Added

- Every page, in both languages, has a Markdown version at its address plus
  `.md`: `/en/foundations/scaling-laws.md` for a chapter, `/en/index.md` for
  the home page. It is written for AI agents and other tools that read text
  rather than render the reader. It opens with the page's title, address,
  part, review date, license, and the address of the same page in the other
  language. Equations come as TeX, tables as Markdown tables, callouts as
  quoted notes, runnable cells as code blocks, and each figure as its
  numbered caption linked to the figure on the page. Every link is a full
  address, so the text reads the same when copied out of the site. The home
  page's version lists the whole book's contents.
- `/agentweb.json` lists every page in reading order, English first, with
  its title, description, part, review date, the address of its Markdown
  version, and the same page in the other language. It is the index the
  site's robots.txt, sitemap, llms.txt and Markdown responses are generated
  from.
- The site states how crawlers and AI tools may use the book, and gives them
  the book in a form they read directly. `/robots.txt` allows search indexing
  and use in AI answers and refuses AI training, in the Content Signals
  format, with the policy text that makes the refusal a reservation of rights
  under EU copyright law. `/llms.txt` and `/zh/llms.txt` list every page of
  their edition with its description and a link to its Markdown version, and
  `/llms-full.txt` and `/zh/llms-full.txt` hold every page's Markdown in
  reading order. A tool that asks for Markdown at a page's own address
  (`Accept: text/markdown`) receives the Markdown version, and every page
  names that version in its head. `/sitemap.xml` now gives each page's review
  date. Each page also describes itself in schema.org structured data: the
  home page as its edition of the book, with author, publisher and license,
  and every other page as a chapter of it, with its place in the book and the
  same chapter in the other language.

### Fixed

- Every link on every page is now written from the site root
  (`/en/foundations/...`) instead of relative to the page it sits on. A
  crawler that resolved relative links against the address it had asked for,
  not the page it received, turned each link into a new invented address;
  a root-relative link names the same page from anywhere.
- Eight reference titles showed a fragment of markup, such as
  `<span class="nocase">TPU v4</span>`, around a word the bibliography
  protects from lowercasing. They now show the word alone.

## v0.10.5 - 2026-09-26

### Added

- The reader measures how pages load for the people reading them: load
  timing, Core Web Vitals (largest contentful paint, interaction to next
  paint, layout shift) and the book's own requests. The measurements go to
  the book's server, never to a third party, and carry no cookie and nothing
  that identifies a reader; query strings are removed from the addresses they
  record. The measuring code is fetched only after a page has finished
  loading and gone idle, so it does not slow reading.

## v0.10.4 - 2026-09-25

### Changed

- An address that matches no page now answers 404 with a short page, in
  English and Chinese, that links to both editions. It used to redirect to
  the home page. A crawler that resolved the home page's links against the
  address it had asked for turned every such redirect into more invented
  addresses, at about twenty requests a second; a 404 gives it nothing to
  follow, and search engines no longer see those addresses as copies of the
  home page. Old chapter addresses from before the reorganization still
  redirect to their new pages.

## v0.10.3 - 2026-09-25

### Changed

- Server telemetry names each request by the route it took instead of its
  raw URL: a language home, a part or top-level page, a chapter, a build file
  such as the search index, an asset by type, a legacy redirect, an API
  endpoint, or an unknown path that falls back to the home page. The name is
  the span name and the `http.route` attribute on traces and on the request
  metrics, which are recorded for every request, so traffic, errors and
  latency can now be split by route. A crawler composing URLs out of the home
  page's relative links had produced over ten thousand distinct operation
  names a day; those requests now appear together as `GET /{unknown}`.

## v0.10.2 - 2026-09-25

### Fixed

- The site went down after v0.10.0: the server compressed every response on
  the fly from a full in-memory copy of the file, and a few concurrent
  requests for the large search indexes (8.5 MB in Chinese) ran the pod past
  its 192 MiB memory limit, so it was killed and restarted in a loop. Pages
  and search indexes are now compressed once at build time and streamed as
  stored, and the pod's limits are raised to 512 MiB and one CPU.
- The book on the home page showed jagged edges while tilting. Its tilted
  layers now carry a transparent outline so their edges are smoothed.

### Changed

- Share cards for Slack, X and LinkedIn are redrawn in the site's ink palette
  with one red accent. Each keeps its content in the center square that
  Slack's thumbnail shows: the book's cover on the home card, the part,
  chapter number and title on a chapter card.

- Wiring the Application Stack is restructured as one arc: the reference
  architecture, the three paths, then one section per seam (model gateway,
  tool seam, retrieval and evidence, identity and credentials, telemetry),
  each holding its tools, configuration and contract, then the reference
  stacks and the integration release. It had been a concrete first half
  followed by a separate run of rules that revisited the same components.
  Its code example is vendor-neutral: an OpenAI-compatible client against the
  gateway and an MCP tool server over Streamable HTTP.
- The chapter's address is now practice/wiring-the-application-stack; the
  old addresses redirect to it.

## v0.10.1 - 2026-09-25

### Fixed

- On phones, the home page's title page repeated the cover's title,
  subtitle and author in large type directly under the cover. Stacked, it
  now shows only the reading actions and the edition details; the title
  remains the page's heading for screen readers.

## v0.10.0 - 2026-09-25

### Added

- A new Practice chapter, Wiring the Training Stack, assembles the stack a
  model builder runs: a reference architecture from data plane to release,
  the stages from pretraining to agentic RL, one section per seam (data
  plane, cluster and job, checkpoint store, rollout fleet, environments and
  verifiers, evaluation gate, release artifact) with its tools, configuration
  and contract, three reference stacks, the arithmetic of a run, and what
  releasing a model as a provider involves. It has a runnable simulation of
  synchronous against asynchronous RL. The theory chapters whose mechanisms
  it puts into practice now point to it.

### Changed

- Wiring the Stack is now titled Wiring the Application Stack, to pair with
  the new training chapter. Its address is unchanged; the Practice chapters
  after it are numbered one higher.
- The home page opens like a book: a title spread with the cover beside a
  title page (title, subtitle, author, a Start reading action, the edition,
  language and license), then the contents by part, then the Preface.
- The cover is drawn in SVG instead of two raster images, in the site's ink
  palette with one red accent, in both languages and both themes, and shows
  in full without script. The front is a cross-section of the book's parts
  from compute to governance with a capability's path through them; the back
  is an engineering drawing of a rack row with a title block. Hovering tilts
  the book toward the pointer; a click, a tap, Enter or Space turns it over.
  Under reduced motion it does not tilt, and the faces swap without turning.
- "On this page" starts closed on the home page, where it would cover the
  title spread.

## v0.9.7 - 2026-09-25

### Changed

- Callout text is set a step smaller and in a muted color, so it reads as an
  aside next to the body text. Where the window leaves a margin beside the
  text, the callout's label hangs in that margin as a marginal note.

## v0.9.6 - 2026-09-25

### Fixed

- Scrollbars in the reader, the sidebar's among them, were always visible,
  because the reader styled them and a styled scrollbar is never hidden. The
  style now applies only where the system shows scrollbars permanently;
  elsewhere they hide until scrolling, as the system does.

## v0.9.5 - 2026-09-25

### Added

- Every section heading ends in a link to that section. It appears on hover
  or keyboard focus (faintly on touch screens), puts the section's address in
  the address bar, and copies the full link, so a section can be shared and
  opens at its own position.

## v0.9.4 - 2026-09-25

### Fixed

- Bullets and numbers of top-level lists hung outside the text column, left
  of the section heading, since v0.9.1. Lists are indented inside the column
  again.

### Changed

- Callouts (the dated "As of" blocks, "What's contested" and "Constraint
  arrow") are set like a printed sidebar: a rule above, a small label, text a
  step smaller than the body and a hairline below, instead of a tinted box
  with a colored left bar.

## v0.9.3 - 2026-09-25

### Fixed

- The search field and the other header items moved sideways when the
  reading progress reached 100%, because the count was set in a box narrower
  than "100%". The count now keeps one width.

### Changed

- "On this page" shows its full list whenever it is open, at every window
  width; the header button opens and closes it. The title-only form that
  opened on hover is gone.

## v0.9.2 - 2026-09-25

### Fixed

- The header and sidebar moved with the page when it bounced at the top or
  bottom of a chapter. They are now fixed to the window, so only the page
  bounces.

### Changed

- "On this page" floats over the top right of the page instead of taking a
  column, so opening or closing it no longer moves the text. Where the full
  card would cover the ends of the text lines, it shows only its title and
  opens on hover, keyboard focus or a tap.

## v0.9.1 - 2026-09-25

### Changed

- The reading measure is wider: Codex, the default, sets 828 px of text in
  English and 756 px in Chinese, Manuscript 720 px and 684 px. Code cells,
  code blocks, tables and display math break out of the measure into the
  full column, up to 1,296 px: a code cell sets its code beside its output,
  and code blocks and tables grow only as far as their content needs.
- "On this page" is a card pinned to the top right, as tall as its list,
  instead of a full-height column with its own rule.

## v0.9.0 - 2026-09-25

### Fixed

- The Codex and Manuscript layouts rendered the same 640 px column at the
  default text size, because both widths fell below the column's minimum.
  Codex, the default, is now 756 px in English and 720 px in Chinese, and
  Manuscript 666 px and 648 px.
- A malformed response from the view counter made the reader fail after
  load and remove the chapter text from the page. The counts now render only
  from a well-formed response, and the account, view-count, bookmark and
  comment widgets each fail on their own without affecting the page.

### Changed

- Eight chapters outside the Practice part regain explanation and evidence
  the August 2026 rewrite had removed, each item checked and updated or
  dropped: Memory Systems, The Harness, Embeddings and Representation
  Learning, Security and Authorization, Benchmarks as Measurement Contracts,
  Evaluating Agents and Capabilities, Frameworks and Automatic
  Differentiation, and Compute Markets and Unit Economics.
  Each gains a runnable example that implements its mechanism and checks
  the result.
- Search opens with the pages read most recently, or starting pages on a
  first visit, and a row of suggested topics.
- Runnable Python cells show every figure a cell draws, in order, and play a
  matplotlib animation with the same play, pause, step and scrub controls as
  the book's figures, with a frame counter. Under reduced motion nothing plays
  and the step buttons move one frame at a time.
- The runnable cells across the book implement the mechanism of their
  section, draw the result, and check it against a closed form, an exact
  computation or a second method, instead of printing a few numbers. Among
  them: a BPE trainer and encoder, KV-cache decoding against full
  recomputation, a ring all-reduce, continuous batching until the knee,
  speculative decoding that matches the target distribution, a 2-D diffusion
  sampler, DPO converging to its closed-form optimum, tree search against a
  misleading heuristic, checkpointing under random failures, hybrid retrieval
  with rank fusion, a cluster bootstrap, and a sparse autoencoder recovering
  planted features. Cells that only restated a table or a figure were
  removed, and chapters whose mechanism is algorithmic and had no cell gained
  one.

## v0.8.0 - 2026-09-24

### Changed

- The eight Practice chapters regain the concrete material a rewrite in
  August 2026 had removed, each item checked against current sources and
  updated or dropped: comparison tables of hosted and open-weight models,
  serving engines, on-device runtimes, fine-tuning engines and managed
  services, queues, vector stores and evaluation tools, configuration
  examples and worked cost numbers. Wiring the Stack again draws a
  reference architecture with named components and adds reference stacks
  for three kinds of product. Their runnable examples now implement the
  mechanism they illustrate and check a result.
- The reading frame is flat and edge to edge: a 48 px sticky header, a
  navigation column on the left and an "On this page" column on the right,
  separated by 1 px rules, with no floating panels, article card or glass.
  The page itself scrolls, so elastic scrolling, scroll restoration, links
  to a section and find-in-page behave as in any web page. Body text is full
  contrast at about 70 characters per line, the "On this page" column moves
  into a drawer where it would narrow the article, phones get 16 px margins,
  and the chapter details, previous and next links, comments and page
  footer take less space.

## v0.7.0 - 2026-09-24

### Added

- Figures across the book are rebuilt on a native figure system: one
  TypeScript module per figure under `app/src/figures/`, rendered to SVG at
  build time for a script-free still and hydrated in the browser with
  controls, a play, pause and scrub timeline, and reduced-motion keyframes.
  Figures on measured data are regenerated by scripts under
  `tools/figure-data/`.
- Multi-Agent Systems covers large agent populations on shared
  infrastructure: channels formed through shared services, coordination
  with no designed topology, state that re-enters later runs, and agents
  that do not escalate to humans.
- Scalable Oversight and Control covers the 2026 alignment audits and
  control research beneath the evaluation incidents; Runtime Safety covers
  the containment lessons; the State of the Field page adds coordination,
  containment and disclosure items.

### Changed

- Graphviz diagrams lay out with the rendered font's metrics, scale to the
  column with an 11 px text floor, ship a narrow phone layout, and take their
  colors from theme tokens, so none scrolls sideways on a phone and dark mode
  covers every color.
- Mermaid is removed from the reader and its CDN loader is gone; lint and the
  tests reject a mermaid fence. Old canvas components are removed as their
  last embeds were replaced.
- `app/scripts/figure-shots.ts` requires a standalone headless Chrome and
  waits for every figure to hydrate.

### Fixed

- Figures that contradicted their captions or data are replaced, and two
  prose claims are corrected (the effect of a KL penalty on over-optimization,
  and when activity P90s add up).
- KaTeX square-root signs no longer collapse under the article's SVG sizing
  rule.

## v0.6.0 - 2026-09-23

### Changed

- Every chapter was reread for wording in English and Chinese: definitions are
  stated positively, slogans and contrast headings are plain claims, terms are
  defined at first use, and second-person address and emphasis-only bold are
  gone. The English text uses American spelling.
- The chapters on fast-moving topics carry evidence checked against primary
  sources as of September 2026, in marked "As of September 2026" blocks that a
  monthly refresh replaces. New material covers latent-space reasoning,
  test-time training, calibration rewards and TypeSafe AI's RLCD, recursive
  self-improvement and AI R&D thresholds, olympiad grading and formal
  verification at scale, evaluation incidents, coding agents, trained sparse
  attention, FP4 caches, current accelerators and export inputs, and the grid
  registration of large computing loads.

### Added

- A dated State of the Field page, `field/2026-09`, after the Epilogue, with
  every item linked to the chapter that explains it. Page URLs strip only a
  two-digit chapter ordinal, so monthly editions keep distinct addresses.
- A review date under every chapter title, read from
  `app/src/data/review-dates.json`, and a Techniques index on the glossary page
  driven by new `status`, `added` and `section` fields in `glossary.yml`.

### Fixed

- Chinese pages no longer show literal asterisks where bold closes next to
  full-width punctuation; the pipeline applies CJK-aware emphasis rules.
- Citation keys that named two different works are split, so each citation
  renders its own source; a test now fails when one key names two works.
  Reference summaries no longer stop at a percent sign.
- Factual corrections, among them METR's corrected time horizon for Claude
  Opus 4.5 (293 minutes, not 320), the compute-matched Chinchilla comparison,
  Kaplan's compute law, the vLLM PagedAttention kernel's removal, Hopper's
  confidential multi-GPU limits, and Chinese display math that now matches
  the English on every page.

### Tests

- Tests check English and Chinese parity (headings, anchors, citations,
  cross-references, display math, interactive figures), that every page
  renders without leaking markup, runnable cells, citations, and links. The
  roughly two hundred tests that pinned prose wording were removed, so a
  wording edit needs no test edit. Nothing changes for a reader.

## v0.5.0 - 2026-09-19

- The comment store serves through the family's database pooler. Serving
  traffic opens `DATABASE_POOL_URL` when the deployment carries it and falls
  back to `DATABASE_URL`, so an installation whose secret predates the pool
  starts unchanged. Migrations keep `DATABASE_URL`: they hold a lock across
  statements that a transaction pooler cannot keep on one connection. The
  pool's own size, and no longer this service's replica count, is its claim
  on the shared database. Nothing changes for a reader of the book.

## v0.4.0 - 2026-09-18

- A reader who administers the installation is recognised by the
  `platform_admin` role their sign-in carries, not by the account flag the
  family retired. Moderating another reader's comment needs that role; an
  organisation owner or admin has no say over the book's comments.
- A release refuses to cut while this repository's CI is red, and the
  refusal says who acts: a budget or policy stop is the maintainer's, a
  flake is re-run, a code failure is fixed and pushed first (ci-gate
  v0.42.0). Nothing changes for a reader of the book.
