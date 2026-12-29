# Dartmouth BASIC on Linux

This is a **partial May 1964 reimplementation**. The interpreter
runs saved programs and provides an interactive editor. All ten
statements described in the surviving May Part I work, and the worked
programs reproduce the manual's displayed values. Four statements use
provisional rules supported by the September–October 1964 record.
Credit transcripts as “Dartmouth BASIC (May 1964) reimplementation.”

## Download and run v0.1.0 on Linux amd64

Download the executable on a 64-bit x86 Linux system. These commands
verify its SHA-256 checksum before marking it executable.
[GitHub release](https://github.com/janbodnar/dartmouth-basic/releases/tag/v0.1.0)

```sh
curl -fLO https://github.com/janbodnar/dartmouth-basic/releases/download/v0.1.0/basic-v0.1.0-linux-amd64 &&
  printf '%s\n' '2ff44fa1de0c29cc324ecddf1a1ffe45b48a59c30cb0f4f1abaa498d28429c45  basic-v0.1.0-linux-amd64' | sha256sum -c - &&
  chmod +x basic-v0.1.0-linux-amd64
```

Create a small saved program and run it. It prints `HELLO, DARTMOUTH`.

```sh
printf '%s\n' '10 PRINT "HELLO, DARTMOUTH"' '20 END' > hello.bas
./basic-v0.1.0-linux-amd64 run hello.bas
```

For interactive editing, run `./basic-v0.1.0-linux-amd64 session` and
enter `HELLO` to begin.

## Build and run from source

Use Linux with Go 1.22 or later. Run these commands from the repository root.

```sh
go build -o ./basic ./cmd/basic
./basic run testdata/original/sum.bas
./basic run testdata/original/sum-step2.bas
```

The two smoke programs print `15.` and `9.` respectively. The exact
stdout records are `" 15.\n"` and `" 9.\n"`. Saved files use UTF-8
with one numbered instruction per nonblank line. LF and CRLF are
accepted, and the `.bas` filename extension is optional. The CLI
validates the full file before execution. It writes program output to
stdout and diagnostics to stderr. Saved-file exit statuses are 0 for
completion, 1 for source, execution or I/O errors, and 2 for incorrect
usage.

Try the [25 runnable BASIC examples](docs/examples.md).

Begin an interactive session with `./basic session`. Enter these lines
in response to the prompts, pressing Enter after each one.

```text
HELLO
446425
M36-2
BASIC
TYPE
30 END
10 LET X = (7+8)/3
20 PRINT X
LIST
SAVE
RUN
```

At `READY.` enter another RUN or enter STOP to end the session. A bare
line number deletes that instruction. Enter a line with an existing
number to replace it. SAVE writes `446425-M36-2.bas` to the current
directory. Use `./basic run 446425-M36-2.bas` to run it directly, or
choose OLD in a subsequent session to edit it again. During a RUN, STOP
cancels execution between instructions and returns to `READY.`.
[Session commands and file naming](docs/evidence.md#batch-11-interactive-session)

## Coverage by edition

The May draft gives a count of 14 statements. Its surviving facsimile
names ten in Part I and ends before Part II. The October manual lists
15, including numbered STOP. The table records the source used for
each implemented statement. [May draft, printed pp. 4–15](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=4)
· [October inventory, printed pp. 56–57](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf#page=62)

| Statement | Evidence and verified behavior |
| --- | --- |
| LET | May pp. 4–7. Scalar assignments, expressions and fresh run state. Indexed targets use the October array rules. |
| PRINT | May pp. 7–8. Numeric formulas, labels, adjacent label and number, comma-separated fields and blank records. Linux spacing and wrapping are tested byte for byte. |
| FOR | May pp. 9–10. Single-letter counter, formula bounds, nesting and STEP. Descending loops and exit indices use October rules. |
| NEXT | May pp. 9–10. Paired counters and active-loop traversal, including the branch to NEXT in the p. 12 sine search. |
| GO TO | May pp. 11–12, 23. Both `GOTO` and `GO TO` resolve numbered targets. |
| IF … THEN | May pp. 11–12. Taken and untaken branches and all six relations using Linux glyphs. |
| DEF | May pp. 13, 21, 23. Single-argument functions, forward calls and references to other variables. |
| READ | May pp. 14–15, 19, 21–22. Shared cursor, fresh reads on each run, clean exhaustion between reads and a source error when the program has no DATA. |
| DATA | May pp. 14–15. Signed literals collected in instruction order, with the May limit of 200 values. October allows 300. |
| END | May pp. 4, 19–20. Final numbered instruction, with absent and misplaced END rejected. |
| DIM | May p. 5 mentions vectors and matrices. October pp. 36–38, 55–57 supply the provisional one- and two-dimensional syntax, inclusive zero-based bounds, default bound 10 and 1,500-element aggregate limit. |
| GOSUB | October pp. 42–44 and September 6 terminal example. One active call and validation of numbered destinations. |
| RETURN | Same subroutine evidence. Execution resumes after the call. A RETURN without an active call is an error. |
| REM | October pp. 43, 45, 57. Numbered remark, including a remark used as a branch target. |

[Rule-by-rule evidence and tests](docs/evidence.md#statements)
· [Reconstructed inventory and later additions](docs/evidence.md#may-inventory-and-later-editions)

| Built-ins | Evidence and verified behavior |
| --- | --- |
| SIN, COS, TAN, ATN | May p. 5. Radian trigonometric inputs and radian inverse tangent result. |
| EXP, LOG | May pp. 5, 13, 21, 23. Natural exponential and logarithm. Linux diagnoses nonpositive LOG arguments and EXP range errors. October documents LOG of the magnitude. |
| SQR, ABS | May pp. 5–6. Square root of the magnitude and absolute value. |
| INT | Named in May p. 6. Truncation toward zero follows October p. 39, with positive and negative arguments tested. |
| RND | Named in May p. 6. October pp. 39–41 describes an ignored argument and repeatability across runs. Linux tests a required dummy argument, draws in `[0, 1)` and repeatability using PCG. |

The saved-file profile rejects numbered STOP, packed semicolon PRINT,
digit-suffixed FOR counters, INPUT and string variables. The first
three are documented in October. Quoted labels remain available in
PRINT. The May terminal STOP is available inside `basic session`.
[Built-in evidence](docs/evidence.md#built-ins-and-arrays)
· [October manual, printed pp. 28–41, 45, 56–57](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf)
· [Kurtz’s notes on later INPUT support](https://www.dartmouth.edu/basicfifty/commands.html)

## Release verification

```sh
go test ./...
go vet ./...
go build -o ./basic ./cmd/basic
```

All three commands passed in clean Linux amd64 checkouts with Go
1.22.12 and Go 1.27.0. Both built binaries ran 24 runnable fixtures and
rejected the two invalid fixtures. The saved-file runs produced the expected program records, including
the two byte-exact summation outputs. [Release audit](docs/evidence.md#batch-12-release-audit)

| Acceptance check | Verified result |
| --- | --- |
| Original summations | Unit step and STEP 2 produce the exact records above. Tests also check the intermediate totals. |
| May p. 21 logarithm mean | `1.5797`, with a forward DEF call. |
| May pp. 21–22 quadratic program | Distinct real roots 3 and −1, repeated root 2 and a conjugate pair with real part 0 and imaginary magnitude 1.41421. |
| May p. 23 subdivision | `.837585` for the polynomial and `.693176` for the replacement exponential function. Tests track the final subdivision step and the exact-zero exit. |
| May pp. 19–20 errors and corrections | The five isolated errors exit with status 1 and empty stdout. The corrected listing runs to DATA exhaustion. The original multi-error listing reports the first error under the Linux CLI contract. |
| Tutorial listings | Complete examples and documented adaptations pass, with row-by-row checks of both numerical tables. |
| May pp. 16–20 session | HELLO, user and problem prompts, BASIC, TYPE, OLD, READY, numbered editing, LIST, SAVE, RUN and STOP have transcript coverage. Both session runs and a run of the saved file agree byte for byte. |

[Fixture index and adaptations](testdata/README.md)
· [Historical output comparisons](docs/evidence.md#batch-10-historical-compatibility)

## Linux behavior and remaining gaps

| Area | Release behavior and impact |
| --- | --- |
| Source glyphs | Power accepts `↑` and `^`. The six comparisons use `=`, `<`, `>`, `<=`, `>=`, `<>`, with Unicode aliases for the compound relations. The May inequality glyph remains unreadable in the comparison scan. |
| Arithmetic | The nine-digit input limit is enforced. Calculation uses binary64, and powers and SQR use the magnitude. Historical rounding, range and arithmetic failure responses remain uncertain. Power binds above a leading sign and chained powers associate to the right in this implementation. Kurtz’s later note describes different precedence and association. |
| PRINT and terminal records | Linux uses LF, sign positions, five 15-character zones and generally six significant digits, with exceptions for short integers and some small decimals. Exact May columns, padding, wrapping and numeric spelling remain open. The quadratic source prints an initial blank record that is absent from the sample result. |
| Part II and random numbers | Direct May evidence is still needed for the four provisional statements, array limits and subroutine semantics, and the INT and RND conventions. RND sequences are repeatable in Linux. The historical random sequence remains unverified. |
| Loops and READ boundaries | Descending loops and final indices follow October. Linux rejects zero STEP and a step too small to advance the counter. Exhaustion between complete READs stops successfully. The May response to a READ that starts with some DATA values but fewer than it needs remains uncertain, so Linux diagnoses a short READ. |
| Time-sharing environment | Linux uses host keystroke handling and wall-clock elapsed time for the interactive TIME record. Local saves persist until removed. Exact May terminal control bytes remain unverified. |

Batches 7–9 remain open for May Part II evidence. The glyph and PRINT
questions recorded in Batches 1 and 10 also remain open. The release
audit stays open while these differences are unresolved.
[Batch checklist](docs/batches.md)
· [Archival leads](docs/evidence.md#remaining-source-work)
