# Research deck playbook

How to turn a research project into a slide deck through a design agent (Claude Design), learned from building the CS 7260 NATS deck. Use it for a new project: you write the slide guide and the figures, the design agent builds the slides, and you review what it returns.

Reference material, in this folder:

- `final_deck.pdf`: the finished NATS deck. Copy its look, structure and tone.
- `make_figures.py` and `figures/`: how its charts were drawn, in the style below.
- `README.md`: the first slide guide sent for that deck. It is an early draft. Where it differs from this playbook, this playbook is right.

## 1. Your job

1. Collect the project's material from the user: the proposal (for the title and the research question), the results and their raw data, and the speakers and time limit.
2. Extract every number the slides will use into small CSV files, and draw the figures yourself from them (section 5). Look at every figure before sending it.
3. Write one slide guide following the structure (section 3) and the rules (sections 4 and 6). Every slide gets its exact title, text, figure file and footnote.
4. Check every number in the guide against the data before sending (section 8). Send the guide once, with the figures, using the message in section 9.
5. Review the returned PDF page by page with the checklist (section 8) and send all corrections in one message. Aim for one review round.

The design agent has no context beyond what you send. Give it exact wording, not intentions.

## 2. What the audience is

A senior professor and research students. They read titles, check numbers, notice unlabelled machines and axes, and ask about noise, baselines and related work. Plain, exact statements win. Anything that sounds like marketing or filler loses trust.

## 3. Deck structure

Sections are named by what they contain, never by the team's internal division of work (no "Part A, Part B, Part C").

1. **Title.** The proposal's title, unchanged, so it matches what the professor approved. One grey subtitle that states the result in plain words. Names and course and term at the bottom. Nothing above the title.
2. **Outline.** Numbered rows: section name in bold and a short lowercase description. No speaker names. Include the conclusion as the last row.
3. **Divider before every section, including the conclusion.** The same layout as the outline, no title: the current row in dark text with its number in the accent colour, the other rows light grey. All row lines the same thin grey.
4. **Motivation and problem** (three slides is enough):
   - Background: one diagram of how the system works, with a grey line under the title saying why the problem exists.
   - Motivation: the one chart that shows the problem, with the headline count in the title.
   - Problem statement: three labelled rows, PROBLEM (one or two sentences), WHY (the causes, short lines), RESEARCH QUESTION (the proposal's question, in bold). A bottom line with the metrics and any hard requirement.
5. **Method sections** (one per part of the work): open with a table or diagram of what was built and why, then one slide per key result. Explain the cause of the most important effect in the main deck, not only in backup.
6. **Evaluation:** start with the setup slide (hardware, runs, controls, noise, and a grey line saying which numbers come from this setup), then the workload table, then results.
7. **Conclusion:** the first row answers the research question directly ("Yes", "No" or "Partly", then why). Then one row per section with its headline number, then next steps.
8. **Questions:** the word "Questions", names and the repository link.
9. **Backup:** cause-level deep dives, correctness and testing, configuration or switch tables, and related work (area, work with authors, venue and year, and its connection to yours).

Pace: about 50 seconds per content slide and 5 seconds per divider. Count slides per speaker against their time.

## 4. Slide rules

Layout and type:

- 16:9, white background, generous margins, one idea per slide.
- One sans-serif font (Inter or Helvetica). Titles about 30 pt, body 20 to 24 pt, footnotes 12 pt. Numbers right-aligned in tables.
- A section tag at the top left (for example MOTIVATION AND PROBLEM, METHOD, EVALUATION, CONCLUSION, BACKUP) and the slide number at the bottom right.
- No stock photos, decorative icons, gradients, shadows or emojis. Diagrams are flat boxes and arrows.

Colour: give each colour one fixed meaning and keep it on every slide and every figure. The NATS deck used: ours orange `#E8743B`, baseline grey `#9A9A9A`, alternative baseline blue `#4C78A8`, policy green `#54A24B`, text `#222222`, secondary text `#666666`. Avoid red against green.

Text:

- The title is the takeaway, one plain sentence with the key number ("Stock's cache is slower than no cache in 42 of 71 workloads"), never a topic label ("Motivation").
- An optional grey line under the title gives context in one sentence.
- At most about 30 words of body text. Short lines with thin separators, not paragraphs or bullet walls.
- No semicolons and no em dashes anywhere. Use two sentences or a comma.
- Write ranges with "to" ("15 to 23%", "0.80x to 1.53x"), never with a hyphen, so they cannot break across lines.
- Ratios as "1.9x". Units as "25.4M msg/s" or "301k req/s".
- No hype or filler words (novel, robust, leverage, seamless, cutting-edge, significant unless tested).
- Define every term the first time it appears, on that slide ("Scan = cache with no index").
- Keep numbers, units and short labels on one line ("4 mechanisms", "(4.9x)", "server-wide").

Footnotes:

- Only on slides with measurements. They say where the numbers come from in reader terms: machine and runs ("Intel Xeon server, 10 runs per point").
- Never file paths, script names, branch names, internal plan or phase names.
- Say when a number comes from a different machine or setup from the rest of the deck.

## 5. Figures

Draw them yourself from the CSVs with a script (see `make_figures.py`) and give the design agent PNG and SVG files. Then look at every image before sending it.

- Font sizes 16 to 19 pt at figure scale, so they stay readable when the figure is placed at half a slide.
- The same palette and the same configuration names as the slides, in every legend.
- At most about ten categories in a bar chart. Use the same rows in a "before" chart and its matching "after" chart, in the same order.
- Value labels on bars and line ends, placed so they do not touch points, axes or each other.
- Legends placed off the data.
- Log axes only when the range needs it, with plain tick labels (0.5x, 1x, 2x) and no minor tick labels.
- If an axis does not start at zero, write "axis starts at ..." inside the chart.
- Heatmaps in shades of one colour (darker = worse), not red and green.
- Tick labels short enough not to collide. Put group names above the bars rather than repeating them under every bar.
- No chart titles inside the figure when the slide title already says it, except a short panel title in multi-panel figures.

## 6. Research content rules

- Every number on a slide traces to a data file you can recompute. Use medians over repeated runs, and say how many runs.
- Report run-to-run spread once, on the setup slide ("median 1.6%, under 3.8% in 90% of cases"), so "within 2%" comparisons are justified.
- Compare against the real baseline (the unmodified system) and against the obvious alternative (for example "feature off"), in the same binary where possible.
- Report losses on the results slides. Name the cases where the method is slower and why.
- State a partial or negative result plainly on its own slide ("The saving is real but small, and the controller does not find these choices on its own yet"). Answer the research question in the conclusion.
- If a claim rests on one machine, say so, and give the second machine's evidence when you have it ("On the Xeon, admission plus lock-free reads alone match all five mechanisms").
- Do not state a finding more strongly than all the data supports. Check it on every dataset you have before putting it on a slide.
- Tables in one slide must not mix sample sizes under one header. Split them or label each row.
- Prepare a likely-questions table for the speakers (bigger baseline, why the negative result, is the best case representative, does it hold on other hardware, how correctness was checked) with one-line answers and their numbers.

## 7. Pitfalls from the NATS deck

Each of these cost a review round. Avoid them in the first guide:

- Speaker names on the outline slide.
- Internal labels (Part A, B, C) in tags, titles and legends.
- File paths and internal phase names in footnotes.
- Semicolons in titles and table cells.
- A 16-row bar chart that could not be read on a projector.
- A red and green heatmap.
- Tick labels colliding, and a legend drawn over a line.
- Undefined terms ("Scan, Dense, Trie", "3 mech.", "duty-cycled").
- A table header saying "10 blocks" over a row that came from 5.
- A research question asked but never answered.
- A truncated axis noted twice in different places.
- A claim from one machine contradicted by the other machine's data.

## 8. Checklists

Before sending the guide:

- [ ] Every number recomputed from the CSVs or raw data.
- [ ] Every figure opened and inspected: no collisions, readable text, correct labels, palette consistent.
- [ ] Every term defined at first use. Every machine labelled.
- [ ] No semicolons, em dashes, hype words, internal labels or file paths in the guide text.
- [ ] Conclusion answers the research question. Losses appear in the main deck.
- [ ] Slide count fits each speaker's time.

When reviewing the returned PDF, page by page:

- [ ] Titles, subtitles and body text match the guide word for word.
- [ ] Numbers match the guide.
- [ ] Figures are the latest files, large enough to read, not cropped.
- [ ] No line breaks inside numbers, units or short labels. Table headers on one line.
- [ ] Section tags, slide numbers and footnotes on every slide that needs them.
- [ ] Divider and outline rows have equal line weights and the right row highlighted.
- [ ] Flow: reading only the titles tells the whole argument in order.

Send all corrections in one message, numbered by slide, ending with "Change nothing else."

## 9. Message to the design agent

Attach the figures (or a zip with them and the data), then paste:

```
I'm attaching the figures and data for a final research presentation. Build the full deck following the guide below exactly: one slide per section, the titles as written, the figures from the attached files, and only the numbers given in the guide or the data. Keep it clean and minimal as the style section says. Draw the diagrams described. When you are done, list anything you could not place or any number you could not find.

<slide guide>
```

The slide guide itself contains, in order: what the deck is (length, audience, speakers and timing table), the style rules from section 4 written out in full, a short background paragraph the deck relies on, then each slide as: number and name with speaker and time, exact title, grey line if any, figure file, exact body text, footnote.
