# Dartmouth BASIC interpreter work batches

Follow [the implementation note](preliminary.md) for historical sources.
The first milestone runs saved programs on Linux in Go. Batch 4 runs
the summation example, batch 10 checks historical compatibility, batch 11
adds an interactive session and batch 12 verifies the full release.

Start the Part II investigation in batch 1. Continue independent work
while evidence is missing, but leave affected batches open. An interim
release may report partial coverage. Full completion requires all 12
batches to meet their criteria.

For each batch, add regression tests, update the evidence register and
check the completion criteria before marking the batch complete.

## 1. Establish the May 1964 language profile

- [x] Create an evidence register with a row per rule. Record the edition,
  printed page, example, host decision, test and any open question.
- [x] Inventory the ten Part I operations. Seek dated evidence for the
  other four operations, arrays, subroutines, INT and RND. Record
  differences from the October edition.
- [ ] Check the unresolved comparison glyphs and PRINT alignment against
  inspectable scans in batches 4 and 10.
- [x] Document Linux symbol substitutions, file conventions, output streams
  and exit codes. Separate historical behavior from host approximations.
- [x] Organize test fixtures into transcriptions, runnable adaptations,
  original examples and invalid programs. Keep page and change notes.

**Done when** every proposed feature has a source or an explicit open
question, and the two summation fixtures from the note are ready to run.

Batch 1 meets its documented-scope criterion. See the [evidence register](evidence.md)
and [fixture index](../testdata/README.md). May Part II, compound comparison
glyphs and exact PRINT alignment remain open in the register and their
dependent batches.

## 2. Load and parse numbered programs

- [x] Initialize the Go module and implement the `basic run FILE` command
  in `cmd/basic`. Report usage errors with status 2 and file errors with 1.
- [x] Read instruction numbers from 1 through 99999, preserve physical
  positions, sort numerically and require END as the last instruction.
- [x] Scan names, numbers, labels, keywords and operators. Parse formulas
  and LET, PRINT and END into a program representation. Extend the parser
  with each later batch. Validate the entire source before execution.
- [x] Test whitespace, duplicate numbers, line limits, invalid names,
  malformed formulas and misplaced END against the recorded rules.

**Done when** parser tests show that out-of-order lines appear in the
intended order in the program representation and diagnostics identify
both the physical location and BASIC number where available.

Batch 2 is complete. `basic run FILE` validates the full source before
starting execution.

## 3. Execute scalar programs and format output

- [x] Create fresh execution state per run. Implement LET, PRINT and END.
  Keep arithmetic and teletype formatting independently testable.
- [x] Test the nine-digit literal limit, decimals, E notation, unary signs,
  precedence, grouping and magnitude-based powers. Document precision,
  rounding, range and arithmetic failures separately from literal limits.
- [x] Check quoted labels, formulas, commas, columns, wrapping, signs,
  significant digits and exponential notation against pages 7–8.
- [x] Send program output to stdout and diagnostics to stderr. Preserve
  earlier output on runtime failure. Test failed writes and repeated runs.

**Done when** the built CLI runs a straight-line calculation with status
0, rejects a later syntax error before printing anything and returns 1
on execution or I/O errors. Compare output bytes for settled formats.

Batch 3 is complete. The [evidence register](evidence.md#scalar-runtime-and-print-choices)
records the May scan comparisons and the provisional Linux formatting rules
for the remaining alignment checks.

## 4. Add branches and loops — first runnable milestone

- [x] Parse GO TO and IF ... THEN. Resolve destinations before execution.
  Test each comparison, taken and untaken branches and missing targets.
- [x] Pair FOR and NEXT before execution. Test nesting, mismatches,
  expression bounds, entry tests, STEP and final indices. Record evidence
  for zero and negative increments before choosing their behavior.
- [x] Build with `go build -o ./basic ./cmd/basic` and run
  `./basic run testdata/original/sum.bas` and the STEP 2 fixture.

**Done when** a test observes successive totals of 1, 3, 6, 10 and 15,
the CLI prints only the final value 15, and the STEP 2 variant prints 9.
Check spacing and line endings separately against the formatting rules.

Batch 4 is complete. The unmodified fixtures produce one Linux PRINT record
each, `" 15.\n"` and `" 9.\n"`. Tests also check the intermediate totals.
See the [control-flow evidence](evidence.md#branch-and-loop-choices).

## 5. Implement READ and DATA

- [x] Collect DATA values in instruction order before execution. Share
  one cursor across READ instructions and branches. Reset it on each run.
- [x] Test multiple DATA lines, reads spanning lines, exactly 200 values,
  201 values and a loop that reads past the last value.
- [x] Document how the historical exhaustion report maps to CLI output,
  diagnostics and exit status.

**Done when** tests verify consumption order across a branch, repeatable
runs and the recorded behavior at the limit and on exhaustion.

Batch 5 is complete. See the [READ and DATA evidence](evidence.md#read-and-data-choices)
for the CLI status and diagnostic choices.

## 6. Implement mathematical functions and DEF

- [x] Add SIN, COS, TAN, ATN, EXP, natural LOG, SQR and ABS. Test radians,
  domain errors and SQR of a negative argument. Compare a negative
  variable cubed with the product of three copies of that variable.
- [x] Collect DEF before execution. Test forward calls, function names,
  argument scope and references to other variables.
- [x] Check INT on negative inputs and the RND calling convention, range
  and sequence. Track unresolved behavior in batch 9.

**Done when** the first worked example calls a later definition and
prints `1.5797`. Independently check the mean of the base-ten logarithms
of 1 through 100 against approximately 1.5797000365. Exclude timing text.

Batch 6 is complete. The [May logarithm example](../testdata/transcriptions/logarithms.bas)
prints `1.5797`. The [evidence register](evidence.md#function-choices) records
the INT and RND choices and the historical questions tracked in Batch 9.

## 7. Implement arrays and dimensions

- [ ] Verify the May syntax for declarations and indexed references,
  index origin, permitted ranks, default dimensions and limits.
- [x] Add parsing, storage and indexed reads and writes for the documented
  forms. Test use in expressions, LET, READ and PRINT where supported.
- [x] Test boundary indices, invalid dimensions, independent elements,
  out-of-range access and fresh storage on a second run.

**Done when** the May rules are established and supported array programs
and invalid cases pass through the CLI. If evidence excludes arrays,
record the source and test rejection of the excluded syntax.

The CLI supports and tests the array rules documented in October 1964.
The [array evidence](evidence.md#array-choices) records the dated example
and implementation choices. Batch 7 remains open for verification of
the exact May Part II rules.

## 8. Implement subroutine calls and returns

- [ ] Verify call and return syntax, legal destinations, nesting rules
  and how subroutines interact with loops and program termination.
- [x] Resolve call targets and maintain return locations per run.
  Exercise repeated calls from different sites and nested calls where
  permitted.
- [x] Test missing targets, returns without a call and any documented
  nesting limit. Verify that a failed run leaves no pending returns.

**Done when** the May rules are established and tests verify the exact
instruction resumed after each call and the documented failure cases.
If evidence excludes subroutines, document and test that exclusion.

The CLI implements the September–October 1964 call and return behavior,
including the documented single active call. See the [subroutine evidence](evidence.md#subroutine-choices)
for loop and termination choices. Batch 8 remains open for verification
of the exact May Part II rules.

## 9. Complete the May language inventory

- [x] Account for all 14 operations by name and source. Reconcile the
  four Part II operations with the features implemented in batches 7–8.
- [x] Implement any remaining verified operations, including parsing,
  validation, runtime behavior and positive and negative CLI tests.
- [ ] Resolve INT and RND questions from batch 6. Test negative INT
  arguments and the documented RND syntax, range and sequence behavior.
- [x] Audit later-edition features separately. Exclude INPUT and string
  variables unless contemporary evidence establishes them for May.

**Done when** each May operation and built-in has a source, implementation
and passing tests. Unidentified operations or unresolved required behavior
keep this batch open.

The [language inventory](evidence.md#may-inventory-and-later-editions)
accounts for ten directly documented operations and four Part II
candidates. REM follows the October specification. CLI tests exercise
all 14 operations in the reconstructed inventory and check the exclusions.
The October INT and RND behavior passes CLI tests. Batch 9 remains open
for direct confirmation of the May Part II inventory and the May INT
and RND details.

## 10. Verify historical compatibility

- [x] Run all three worked programs from page 21 onward through the CLI.
  Check the logarithm example, distinct and repeated real roots, complex
  conjugate roots and both interval-subdivision functions. Compare the
  stopping rule and displayed approximations with the manual.
- [x] Reproduce the errors on pages 19–20. Store expected output,
  diagnostics and statuses in Go tests. Run every tutorial listing.
- [x] Compare numeric precision, printed columns, wrapping, glyphs and
  line endings with the scans. Separate host substitutions from errors.

**Done when** all worked examples and error cases pass their recorded
checks. Explain every intentional host difference and keep unexplained
mismatches open.

The [Batch 10 evidence](evidence.md#batch-10-historical-compatibility)
records the successful CLI runs and the Linux output contract. Exact May
PRINT alignment and wrapping, the initial quadratic blank record, and
the overprinted inequality glyph remain open.

## 11. Add interactive editing and time-sharing commands

- [x] Use pages 16–20 to specify the session lifecycle, RETURN key,
  READY prompt, command syntax and historical terminal responses.
- [x] Add an interactive entry point sharing the saved-program parser
  and runtime. Support entering, replacing and deleting numbered lines
  and listing them in numeric order. A bare number deletes a line.
- [x] Implement LIST, SAVE, RUN and STOP according to the verified
  session rules. Document how saved names map to Linux files.
- [x] Test a scripted session that enters a program, corrects a line,
  deletes another, lists, saves and runs twice. Test recovery from an
  error and compare the saved file's CLI output with both session runs.

**Done when** transcript tests verify prompts, editing, persistence,
execution and session termination. Batch execution remains free of
session prompts and echoes.

Batch 11 is complete. See the [interactive session evidence](evidence.md#batch-11-interactive-session)
for the command transcript, file mapping and Linux terminal behavior.

## 12. Audit coverage and release the interpreter

- [x] On a clean Linux checkout, run `go test ./...`, `go vet ./...` and
  `go build -o ./basic ./cmd/basic`. Repeat the batch 4 smoke tests.
- [x] Publish build and run instructions, edition-specific coverage,
  substitutions, approximations and unresolved differences. Credit
  transcripts as “Dartmouth BASIC (May 1964) reimplementation.”
- [x] Check the coverage report against all 14 operations, built-ins,
  session commands and acceptance examples.
- [ ] Verify that batches 1–11 meet their completion criteria.

**Done when** the clean build, automated tests, historical comparisons
and interactive transcripts pass. Publish any remaining historical
uncertainties with their impact. If required behavior remains unverified
or unimplemented, label the release partial and leave this batch open.

The [release guide](../README.md) labels this release partial. The
[clean-checkout audit](evidence.md#batch-12-release-audit) passed tests,
vet, build and the smoke programs on Linux with Go 1.22.12 and Go 1.27.0.
Batch 12 remains open for direct May Part II evidence and the unresolved
glyph and PRINT differences.
