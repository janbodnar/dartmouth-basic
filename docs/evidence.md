# May 1964 Dartmouth BASIC evidence register

Page numbers refer to the printed manuals. **May** is the May first-draft
facsimile, **Oct** is the October 1 manual, and **Kurtz** is the 2005
retrospective. The facsimile ends at printed p. 23 and omits the Part II
cited on pp. 4–6. Dartmouth Library's catalog record identifies a
1964 copy by the October manual's title. It does not establish a May Part
II. The manual's date defines this project profile. The implementation
used on May 1 remains a separate historical question.

Tests in the register are acceptance cases for the cited batches.
Batch 1's executable regression covers the two original source files.
Batch 2 checks the parser and saved-file CLI, including source diagnostics.
Batch 3 covers scalar execution and PRINT output. Batch 4 runs the
summation fixtures through the CLI. Batch 5 checks READ order, the DATA
limit and exhaustion. Batch 6 checks the math functions, DEF and the
May logarithm listing. Batch 7 checks DIM and indexed access against
the October manual. Batch 8 checks calls, returns and loop interactions.
Batch 9 checks all 14 operations in the reconstructed inventory through the
CLI and tests edition boundaries. Batch 10 checks the full historical listings.

## Statements

| Rule | Edition, printed page and example | Host decision | Test | Open question |
| --- | --- | --- | --- | --- |
| LET | May pp. 1, 4–6, assignment of `(7+8)/3` | Require LET for assignment | B2–3 assignment example yields 5 | |
| PRINT | May pp. 7–8, 21–23, numeric columns, blank PRINT and label followed by an expression | Preserve these forms | B2 parse blank PRINT, labels, expressions and comma-separated fields. B3 and B10 compare records | Exact format below |
| FOR | May pp. 9–10, fifth powers and STEP 2. Counter is one letter and bounds can be formulas | Require a letter for May FOR | B4 both sums and formula bounds | Loop details below |
| NEXT | May pp. 9–10, `NEXT N` | Pair lexically nested loops by counter before execution | B4 nesting, mismatches and branches | Historical effects of jumping across a loop |
| GO TO | May pp. 11–12, 23, both `GOTO 160` and `GO TO 60` appear in the worked program | Accept both spellings and resolve targets before execution | B4 branch and missing target | Other spacing inside keywords |
| IF … THEN | May pp. 11–12, 23, conditional transfer such as `IF Y > 0 THEN 150` | Resolve the destination line before execution | B4 six relations, both outcomes and missing target | Exact May inequality mark |
| DEF | May p. 13, FNC with parameter Z and FNS using external P. P. 21 calls FNL before its textual definition | Register definitions before execution. Bind one local argument and look up other variables at call time | B6 forward call, local parameter and external lookup | Whether the advice against reusing the formal elsewhere was enforced. P. 23's replacement definition has Z as formal and X in the body |
| READ | May pp. 13–15, consecutive READs and repeating a READ after a branch | Assign comma-separated scalar targets from a single cursor per run | B5 order, rewind on fresh run and exhaustion | Indexed targets are tracked in B7 |
| DATA | May pp. 13–15, several comma-separated lists, maximum 200 numbers | Collect signed numeric literals in instruction order during validation | B5 split lines, 200 and 201 values | Exact per-line length limit |
| END | May pp. 4, 19–20, last instruction required | Require one final END after sorting | B2 misplaced, duplicate and absent END | |
| DIM | May p. 5 names vectors and matrices. Oct pp. 36–38, 57 gives DIM with one or two integer bounds | Implement October DIM with inclusive upper bounds and collect declarations before execution | B7 declared and implicit arrays | May keyword, grammar, index origin and defaults |
| GOSUB | Oct p. 44 reproduces a 6 September 1964 run. Oct pp. 42–43, 57 document calls by line number and the single-call limit | Resolve numbered targets before execution. Allow one active call | B8 repeated calls, loop entry, missing targets and rejected nesting | May syntax, nesting and interactions with loops |
| RETURN | The same September run uses RETURN. Oct pp. 42–43, 54, 57 document resumption and illegal return | Resume at the next instruction after GOSUB. Restore caller loops and diagnose an unmatched RETURN | B8 resume location, loop restoration, termination and fresh runs | May semantics and nesting limits |
| REM | Oct pp. 43, 45, 57 documents free-form remarks and allows branches to them. Dartmouth's indexed May fifth-powers listing reads PRINT | Preserve the text after REM and execute the numbered line as a no-op | B9 remark text, branch to REM and fallthrough | May availability |
| Numbered STOP | Oct pp. 45, 56–57 documents an operandless stop. May pp. 17–18 describes the unnumbered DTSS terminal command | Reject numbered STOP in the saved-program profile. Early completion uses a transfer to the final END | B9 reject numbered STOP and preserve terminal STOP as a session feature for B11 | May availability and date of introduction |
| INPUT | May Part I and Oct pp. 56–57 inventories contain no INPUT. Kurtz identifies INPUT with a later version | Reject INPUT in saved programs | B9 CLI rejects INPUT before execution | Check recovered Part II |
| String variables | May p. 5 scalar name rules and pp. 7–8 quoted PRINT labels. Oct pp. 8–11 likewise describes numeric variables | Permit labels in PRINT and reject string variables | B3 quoted labels, B9 CLI rejects string assignment | Check recovered Part II |

## Source, arithmetic and execution rules

| Rule | Edition, printed page and example | Host decision | Test | Open question |
| --- | --- | --- | --- | --- |
| Instruction numbers | May p. 4, 1–99999 and numbered examples | Sort by number and keep physical source locations. Accept leading zeros within a five-digit field | B2 mixed order, boundaries and overlong fields | Historical acceptance of leading zeros and overlong number fields |
| Repeated instruction number | May pp. 16–20, terminal correction replaces a numbered line | Diagnose duplicates in saved files. Use replacement within interactive editing | B2 duplicate, B11 edit | Saved files are a Linux convention |
| Whitespace and case | May pp. 3–5, 21, spacing in exponent notation and mixed case in listings | Support spaces and tabs between tokens and around the E marker and exponent sign. Fold ASCII case outside labels and match keywords as whole alphanumeric tokens | B2 E notation, keyword boundaries and preserved label spaces and case | Historical treatment of embedded spaces, keyword boundaries and terminal case repertoire |
| Scalar names | May p. 5, `A`, `N5`, `X0` | One ASCII letter with an optional digit. Initialize scalar storage to zero for each run | B2 valid and invalid names. B3 repeated runs | Initialization of unread variables in May |
| Numeric literals | May p. 5, 9-digit limit, decimal forms and E notation | Count significand digits during parsing and retain the decimal literal for evaluation | B2 decimals, digit limit, malformed and spaced E notation. B3 evaluation and runtime range | Exact exponent spelling and literal range |
| Grouping and precedence | May pp. 5–6, arithmetic expressions and parentheses | Preserve grouping and the documented precedence tiers. Retain the Batch 2 choice to bind power above prefix signs and associate chained powers to the right. Kurtz gives higher precedence to prefix signs and describes left association in his emulation note | B2 parse tree structure. B3 evaluation | Historical sign versus power and chained powers |
| Power | May p. 5, upward arrow denotes exponentiation of the magnitude | Use `^` as Linux spelling and accept UTF-8 `↑`. Report a runtime error for zero to a nonpositive power | B3 compare a negative variable cubed with repeated multiplication and test zero powers | May zero to nonpositive powers and arithmetic diagnostics |
| Comparisons | May p. 12 shows six relations, with clear `<=` and `>=` and a dark inequality mark. Oct pp. 28–29, 50 give six relations and card equivalents | Accept `=`, `<`, `>`, `<=`, `>=`, `<>` and the UTF-8 aliases `≤`, `≥`, `≠` | B4 true and false for each | Exact May inequality mark and card substitutions |
| Internal arithmetic | May p. 5 associates the nine-digit input limit with accuracy. Kurtz describes roughly 30 bits of precision and base-2 exponent bounds −256 to +255 | Use Go float64 with runtime errors for division by zero, arithmetic outside the representable range and underflow to zero | B3 rounding, range, division by zero and prior output | Exact May rounding, range and overflow/underflow response |
| PRINT labels | May pp. 7–8, 23, blank PRINT and adjacent label and expression | Support blank PRINT, quoted labels and demonstrated adjacency | B3 byte comparisons | Escaped quotes and allowed label glyphs |
| PRINT columns | May pp. 7–8, multiple values separated by commas. Oct pp. 31–35 describes packed output | Use five 15-character zones provisionally. A label immediately followed by a number reserves at least two zones before a comma. Require a field on each side of a comma. Hold semicolon support pending May evidence | B2 comma-separated fields and missing fields. B3 column offsets, wrapping and separators | Exact May zones, margins and trailing separators |
| PRINT numeric fields | May pp. 7–8, 21–23, output such as `1.5797` and `.837585` | Use a sign position and LF records. Apply the numeric rules below | B3 signs, padding, precision, exponent format and rounding edges | Exact May padding, scientific thresholds and spelling |
| Loop traversal | May pp. 9–10, unit step, explicit STEP 2 and expression bounds. Oct pp. 29–30 give negative STEP, entry tests and final indices | Apply the rules below | B4 bounds, nested loops, skipped loops, negative and zero step and final index | May descending loops, zero STEP, bound evaluation timing and final index |
| DATA exhaustion | May p. 15, repeated READ stops when values run out. The quadratic listing on pp. 21–22 uses this for termination | Preserve earlier output. Use status 0 after a complete final READ and status 1 for a short READ. Reject READ without any DATA before execution | B5 exhaustion loop and CLI status tests, B10 quadratic and no-DATA cases | May behavior if a READ partially exhausts DATA |

## Built-ins and arrays

| Rule | Edition, printed page and example | Host decision | Test | Open question |
| --- | --- | --- | --- | --- |
| SIN | May p. 5, radians | Use radian input | B6 SIN(0) and SIN(π/2) | |
| COS | May p. 5, radians | Use radian input | B6 COS(0) | |
| TAN | May p. 5, radians | Use radian input | B6 TAN(π/4) | Historical handling near poles |
| ATN | May p. 5, inverse tangent | Radian result | B6 ATN(1) | Historical rounding |
| EXP | May p. 5, natural exponential | Use natural exponential | B6 EXP(0) and overflow | Historical overflow response |
| LOG | May pp. 5, 13, 21, natural log and derived base-ten log | Use natural log and report a runtime error on nonpositive input | B6 LOG(1), nonpositive input and logarithm example | Exact May behavior for nonpositive input |
| SQR | May pp. 5, 21–22, root of magnitude and negative-discriminant example | Return root of magnitude | B6 SQR(-4) produces 2 | Whether May also warned, as Kurtz remembers |
| ABS | May p. 5, magnitude | Use absolute value | B6 ABS(-4) produces 4 | |
| INT | May p. 6 names it. The 6 September run reproduced on Oct p. 44 uses INT(X/Y). Oct p. 39 gives INT(-7.8) = -7, and Kurtz corroborates truncation | Truncate toward zero following the October manual | B6/B9 positive and negative argument | May Part II confirmation of behavior |
| RND | May p. 6 names it. Oct pp. 39–41 describes ignored argument and repeatable run sequence, with a September 6 terminal example. Kurtz corroborates dummy argument | Require one dummy argument and use a repeatable PCG sequence in [0, 1) | B6/B9 ignored argument, range and repeated runs | May argument syntax, endpoints, generator, seed and output sequence |
| Array references and storage | May p. 5 establishes vectors and matrices. Oct pp. 36–38, 55–57 gives one/two subscripts, bounds inclusive from 0, defaults through 10 and 1500 aggregate elements. The run on p. 37 is dated 6 September | Implement the October rules provisionally with zero-filled storage on each run | B7 ranks, bounds, READ/LET/PRINT and fresh state | May origin, dimension limits, default sizes and index conversion |

## Linux files and streams

| Rule | Historical reference | Linux contract | Test |
| --- | --- | --- | --- |
| Invocation | May pp. 16–20 uses terminal RUN | `basic run FILE` with exactly one file operand, status 2 for usage errors. The `.bas` suffix is conventional | B2 usage and files with or without suffix |
| File representation | May pp. 4, 16–20 uses numbered teletype lines | UTF-8 text with one instruction per nonblank line. Accept LF, CRLF and an optional final newline. Count physical blank lines in diagnostics. Preserve label contents without imposing a teletype width on source lines | B2 line endings, blank lines, long source line, file errors and source positions |
| Source validation | May pp. 19–20 gives compile-time diagnostics, including a program containing READ without DATA | Validate before execution and report the first source error. Include filename, physical line, one-based byte column and BASIC number where available | B2 CLI source errors. B3 late syntax error leaves stdout empty. B10 tests all five manual defects |
| Streams | May pp. 16–23 shows program text and system messages on one terminal | Program output to stdout, diagnostics to stderr. Saved-file runs omit prompts, echoed source and timing text. Keep successful writes before a runtime failure | B3 streams, late failure and failed writes |
| Completion | May p. 4 uses END, pp. 15, 19–20 show stops and errors | Status 0 for normal completion including DATA exhaustion between reads, 1 for source, execution or I/O errors, 2 for usage | B2/B3/B5 status table |
| Interactive commands | May pp. 16–20 shows teletype RETURN, READY, editing, LIST, SAVE, RUN and STOP | Use `basic session` for HELLO, TYPE or OLD, editing and execution. Map the user and problem numbers to a local BASIC file | B11 transcripts verify editing, save and reload, repeat runs, error recovery and STOP |

## Scalar runtime and PRINT choices

- The nine-digit rule counts decimal significand digits at parse time.
  At execution, decimal literals are rounded to the nearest binary64 value.
  Go floating-point operations use binary64 with 53 bits of precision.
  Finite subnormal values are permitted down to approximately
  `4.94E-324`. The largest finite magnitude is approximately `1.80E308`.
  The interpreter reports non-finite results and nonzero magnitudes that
  underflow to zero. A failed PRINT formula leaves earlier records intact
  and emits none of that statement's output. A write failure can leave
  part of the current output on the destination.
- The May scan shows `.5`, `.866025` and `1.` in separate columns on p. 8.
  On p. 22 a label followed immediately by a value uses about two columns
  before the next comma-separated field. Exact whitespace is still open.
  The Linux layout uses five 15-character zones, counts each UTF-8 rune
  in a label as one position and pads to the next field with spaces.
  Long labels wrap without truncation and numeric fields wrap intact.
  PRINT ends with LF, with padding only between fields. A blank PRINT
  emits one LF. [May facsimile, pp. 7–8](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=6)
  · [May facsimile, pp. 21–22](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=13)
  · [October column rules](https://www.bitsavers.org/pdf/dartmouth/dtss/196410_BASIC.pdf#page=37)
- Numeric fields reserve a leading space for nonnegative values and a
  minus sign for negative values. Both signed zeros display as ` 0.`.
  Exact integers through nine digits print in full with a decimal point.
  Other values round to six significant digits, using nearest rounding
  with ties to even. Fractional trailing zeros are omitted. Use scientific
  notation for rounded exponents below −1 or at least 6, with a fixed
  decimal exception for small values that round-trip through six places
  after the point. Scientific notation uses a space before uppercase `E`
  and an unpadded decimal exponent, with a minus sign for negative exponents.
  The October rules inform the digit and threshold choices. [October numeric rules](https://www.bitsavers.org/pdf/dartmouth/dtss/196410_BASIC.pdf#page=40)

## Branch and loop choices

- May p. 12 prints `<=` and `>=`. The inequality entry in the relation table is overprinted. The
  blotted relation in the p. 21 quadratic program is read as equality
  from the repeated-root branch. The Linux inequality spelling `<>` follows the October table. Unicode equivalents are host
  aliases. [May comparison table](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=8)
  · [May quadratic listing](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=13)
  · [October comparison table](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf#page=35)
- May pp. 9–10 show unit increments, STEP 2 and formula bounds. October
  pp. 29–30 give inclusive entry tests for either step direction and
  retain the last counter value on normal exit. An empty loop leaves
  the counter at its start minus its step. The interpreter uses those
  rules and evaluates start, limit and step once at FOR entry, before
  it assigns the counter. NEXT advances the current counter value and
  tests it with binary64 comparisons. [May loop examples](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=7)
  · [October loop rules](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf#page=35)
- The May and October sections leave zero STEP unspecified. GE's 1970
  guide documents that a zero step could loop indefinitely. The Linux
  runtime diagnoses zero STEP at FOR and a nonzero step rounded away at
  NEXT if the loop would otherwise continue. [GE 1970 reference, loop section](https://www.bitsavers.org/pdf/ge/MarkII_Timesharing/711224B_BASIC_Language_Reference_Manual_Nov1970.pdf#page=27)
- Resolve every branch target and pair FOR/NEXT in numeric order before
  execution. Nested loops use distinct counters. A taken branch drops
  the loops it leaves and can target FOR to start a new traversal.
  Transferring into an inactive body or its NEXT is a runtime error.
  A branch within an active loop can target NEXT, as in the May p. 12
  sine search. [May branch into active NEXT](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=8)

## READ and DATA choices

- DATA contributes signed numeric literals in increasing BASIC instruction
  order, including lines skipped by branches. The program-wide limit is
  200 values. The DATA line that puts the total over 200 gets a source
  diagnostic on stderr and status 1 before any program output. DATA literals
  use the existing nine-digit significand limit and binary64 range checks.
  [May READ and DATA discussion](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=9)
- Each run starts at the first DATA value. READ fills its comma-separated
  targets from left to right and can span DATA lines. Branches leave the
  cursor at its current position. [May READ and DATA discussion](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=9)
- The May examples use exhaustion to stop repeated reads. The Linux CLI
  preserves all prior PRINT output. A READ begun after the final value
  was consumed by a complete READ ends the program with status 0 and
  empty stderr. A READ with some values left but too few for its targets
  returns status 1 and reports `out of DATA` on stderr. A program with
  READ and no DATA is a source error at the first READ in BASIC number
  order, as supported by the p. 19 compile-error example. The exact
  diagnostic text, stream and status are Linux choices. [May exhaustion example](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=10)
  · [May quadratic listing](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=13)

## Function choices

- The May formulas use radians, a natural logarithm and the square root
  of the argument's magnitude. Linux uses binary64 math, a runtime error
  for nonpositive LOG arguments, and range errors when EXP overflows or
  underflows to zero. SQR returns the root of the magnitude for a
  negative argument. The October manual describes LOG of the magnitude.
  [May formulas](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=5)
  · [October formulas](https://www.bitsavers.org/pdf/dartmouth/dtss/196410_BASIC.pdf#page=17)
- DEF accepts one scalar parameter and names FNA through FNZ. Calls
  evaluate their argument in the caller's scope. The body sees its own
  parameter and the current global values of other variables. Linux
  reports duplicate definitions and undefined functions during source
  validation and reports a runtime error on recursive calls.
  [May DEF discussion](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=9)
  · [Kurtz's notes](https://www.dartmouth.edu/basicfifty/commands.html)
- The May manual names INT and RND and refers readers to Part II. The
  October manual supplies the truncation rule, required dummy argument
  and repeatable sequence for this implementation. RND skips evaluation
  of the dummy expression and draws from a shared PCG stream with a
  fixed seed for each run. Its exact sequence and half-open interval
  are Linux choices. Batch 9 tracks confirmation of the May behavior.
  [May formulas](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=5)
  · [October INT and RND](https://www.bitsavers.org/pdf/dartmouth/dtss/196410_BASIC.pdf#page=45)

## Array choices

- The surviving May draft identifies vectors and matrices and assigns
  their rules to Part II. The October manual reproduces a 6 September
  program that reads list and table elements and uses a scalar with
  the same name as a table. This dates indexed use by September.
  Exact May syntax, bounds, and capacity still need a May source.
  [May formulas](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=5)
  · [6 September sales program](https://www.bitsavers.org/pdf/dartmouth/dtss/196410_BASIC.pdf#page=43)
- The October rules give each array a single-letter name and one fixed
  rank of one or two. The same letter can independently name a scalar.
  Subscripts are expressions with nonnegative integer values. Each
  axis starts at 0 and ends at 10 by default. DIM supplies inclusive
  upper bounds and can declare multiple arrays on one line. The aggregate
  capacity is 1,500 elements, counting the zero cells.
  [October arrays](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf#page=42)
  · [October DIM examples](https://www.bitsavers.org/pdf/dartmouth/dtss/196410_BASIC.pdf#page=44)
  · [October limits](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf#page=61)
- The implementation takes unsigned decimal integer literals in DIM,
  resolves all declarations before execution, and counts all declared
  and implicitly referenced arrays toward the limit. Duplicate
  declarations and conflicting ranks are source errors. A fractional
  or out-of-range subscript at execution reports the failing BASIC line.
  Each run starts with zero-filled arrays. READ assigns targets from
  left to right, so a later subscript can use a value read earlier in
  the same statement.

## Subroutine choices

- The surviving May draft refers four operations to Part II. The
  October manual reproduces a 6 September DTSS run that calls a GCD
  subroutine from two sites and returns to their respective successors.
  The September run establishes use by that date. Exact May behavior
  still needs a May source.
  [May statement inventory](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=4)
  · [6 September GCD run](https://modal-cdn.com/BASIC_Oct64.pdf#page=50)
- GOSUB takes a line number. An undefined target is a source error.
  RETURN takes no operand and resumes at the next instruction after
  the call in numeric order. The October manual warns that nested
  calls fail. Linux reports an attempted second active GOSUB and a
  RETURN without a pending call as runtime errors at the failing
  instruction. [October call and return](https://modal-cdn.com/BASIC_Oct64.pdf#page=48)
  · [October nesting warning](https://www.bitsavers.org/pdf/dartmouth/dtss/196410_BASIC.pdf#page=49)
  · [October illegal return](https://modal-cdn.com/BASIC_Oct64.pdf#page=60)
- Linux applies the branch rule to subroutine entry. The destination
  may be inside a loop whose FOR is active. A call saves the caller's
  FOR/NEXT frames. A RETURN discards callee loop state and restores
  those frames. Variables, including loop counter values, and the DATA
  cursor remain shared. END terminates the whole run even with a
  pending call. Each run begins with no pending return.

## May inventory and later editions

| Evidence | Operations |
| --- | --- |
| Ten named in surviving May Part I | LET, PRINT, FOR, NEXT, GO TO, IF … THEN, DEF, READ, DATA, END |
| Four candidates for May Part II | DIM, GOSUB, RETURN, REM |
| Additional operation in October's 15-operation inventory | Numbered STOP |

- May states the total of 14 and refers four operations to Part II.
  May's reference to vectors and matrices supports DIM, and a
  6 September run establishes GOSUB and RETURN by that date. REM
  is the remaining candidate after setting aside numbered STOP.
  Dartmouth's indexed May fifth-powers listing reads PRINT. The
  alternate OCR reading PREM gives no reliable date for REM.
  [May statement count](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=4)
  · [May formulas](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=5)
  · [May fifth-powers listing](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=7)
  · [September GCD run](https://modal-cdn.com/BASIC_Oct64.pdf#page=50)
  · [October statement inventory](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf#page=62)
- The October manual documents REM as a numbered remark with no effect
  on execution, including when a branch targets it. The CLI implements
  this rule provisionally and preserves the full text after the keyword.
  Part II remains the evidence gap for all four candidates.
  [October REM examples](https://modal-cdn.com/BASIC_Oct64.pdf#page=51)
- May describes typing STOP at the terminal to interrupt activity.
  October gives numbered STOP as shorthand for jumping to the final
  END. This makes numbered STOP the strongest candidate for the extra
  October operation. The saved-program CLI rejects both numbered STOP
  and terminal commands. B11 tracks the terminal command.
  [May teletype commands](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=11)
  · [October numbered STOP](https://modal-cdn.com/BASIC_Oct64.pdf#page=51)
- INPUT and string variables stay outside the saved-program profile.
  Kurtz identifies INPUT as a feature of a later version and
  distinguishes quoted PRINT labels from string variables. The CLI
  also rejects packed semicolon PRINT and digit-suffixed FOR counters.
  The May 200-value DATA limit still applies. Zero-based array bounds
  follow October provisionally as described above.
  [Kurtz's notes](https://www.dartmouth.edu/basicfifty/commands.html)
  · [October limits and statement forms](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf#page=61)
- The CLI checks negative INT, the required RND dummy argument, the
  output range, successive draws and repeatability across runs.
  The October manual and Kurtz support truncation toward zero and a
  dummy argument. October also documents a repeatable sequence and
  includes a September terminal example. The exact May rules and
  original random generator remain open. Linux uses its documented
  PCG sequence.
  [October INT and RND](https://www.bitsavers.org/pdf/dartmouth/dtss/196410_BASIC.pdf#page=45)
  · [September RND example](https://www.bitsavers.org/pdf/dartmouth/dtss/196410_BASIC.pdf#page=46)
  · [Kurtz's notes](https://www.dartmouth.edu/basicfifty/commands.html)

## Remaining source work

- May's text identifies the exponent glyph as an upward arrow. October
  scan text sometimes extracts letter O as `(/)` or similar in keywords.
  Linux uses ordinary ASCII O in keywords. The indexed May text also
  varies between caret and arrow in examples. Original glyphs and column
  positions should be recorded against page images in historical fixtures.
  Batches 3 and 4 checked the rendered PRINT and comparison examples.
  Exact PRINT whitespace and the May inequality mark remain open.
- The strongest archival lead is the Thomas E. Kurtz papers,
  **MS-1144 Box 10**, which Rauner describes as his collection of BASIC
  texts. The public description leaves the presence of Part II open.
  The John G. Kemeny papers are **MS-988**. A dated May draft or early
  compiler listing could establish exact syntax and limits. Track arrays
  in B7, subroutines in B8 and the full operation and built-in inventory
  in B9. [Rauner on Box 10](https://raunerlibrary.blogspot.com/2022_06_12_archive.html) ·
  [Rauner collection identifiers](https://raunerlibrary.blogspot.com/2011/11/goto-line-1.html)

[May 1964 facsimile](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf) ·
[October 1964 manual](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf) ·
[Thomas E. Kurtz's 2005 notes](https://www.dartmouth.edu/basicfifty/commands.html) ·
[Dartmouth Library catalog exhibit](https://exhibits.library.dartmouth.edu/s/OnSolidGround/item/89) ·
[Dartmouth's BASIC history](https://www.dartmouth.edu/basicfifty/basic.html)

## Batch 10 historical compatibility

The saved-file CLI ran the three worked programs, including the second
function for the subdivision example. The [fixture index](../testdata/README.md)
records the tutorial listings, fragment adaptations and source readings.
[Go regressions](../cmd/basic/manual_test.go) check stdout, stderr and status,
including each row of the two numerical tables.

| Worked program | Scan and Linux CLI comparison |
| --- | --- |
| Logarithms, p. 21 | The forward DEF call produces `1.5797` in both. The independently calculated mean is about 1.5797000365. |
| Quadratic, pp. 21–22 | Both display 3 and −1 for the distinct roots, 2 for the repeated root and 0 ± 1.41421i as real and imaginary parts. The program stops successfully when another READ finds all nine values consumed. The result on p. 22 says `READ PART` where line 210 says `REAL PART`. The CLI prints the label from the program. |
| Subdivision, p. 23 | Both display `.837585` for the polynomial and `.693176` for the replacement `EXP(X)-2`. The latter reads the current global `X` even though the formal parameter is `Z`. The listing exits immediately if `Y = 0`, or updates `X` by ±`D` and exits when `D < .0001`. Both versions reach the threshold on the 14th evaluation with `D = 1/16384`. The final values are exactly `13723/16384` and `11357/16384` in binary64. A CLI test checks these fractions before rounding. |

[Worked programs 1 and 2, pp. 21–22](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=13)
· [Worked program 3, p. 23](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=14)

### Error listing

The p. 19 transcript reports five compilation errors together. The
Linux CLI rejects the original file at its first error. The regressions
then reintroduce each defect individually into the p. 20 corrected
listing. All six failing runs have empty stdout and status 1. The
isolated diagnostics below follow the file path on stderr.

| Manual defect | Linux diagnostic after the path |
| --- | --- |
| Implicit multiplication in `XY` | `:3:12 (BASIC 30): invalid scalar name "XY" (expected a letter with an optional digit)` |
| Unclosed PRINT label | `:5:10 (BASIC 45): unterminated quoted label` |
| Instruction 110 follows END | `:10:1 (BASIC 100): END must be the last instruction in BASIC number order` |
| Missing destination 50 | `:4:1 (BASIC 40): undefined destination BASIC 50` |
| READ with no DATA anywhere in the program | `:2:1 (BASIC 20): READ requires DATA in the program` |

The corrected program prints `LESS THAN 5`, `OK` and `OK` on successive
records, with empty stderr and status 0. Its first pass uses `Z = 4`,
and its second uses `Z = 6`. The third READ stops on exhaustion.
[Error and correction listing, pp. 19–20](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=12)

### Output and formatting differences

- **Numbers.** The displayed digits, minus signs, decimal points on
  integers and omitted zero before fractions agree for the worked examples
  and the p. 8 sine record. Linux reserves a space for the positive sign.
  The scan shows some positive fields flush with the label above them,
  including the first field of the p. 8 sine record and the logarithm on
  p. 21. The sample values establish their displayed digits, while the
  range, rounding ties and scientific notation rules remain the Linux
  choices described under [scalar runtime and PRINT choices](#scalar-runtime-and-print-choices).
- **Columns and wrapping.** Linux uses five 15-character zones, with
  field starts at columns 1, 16, 31, 46 and 61. The p. 22 quadratic
  coefficient rows show roughly 14–15 character intervals. The second
  root and the imaginary-part label land about two such intervals in,
  consistent with the Linux two-zone reservation for a label with an
  adjacent number. The p. 8 sine record is spaced more widely and
  unevenly. None of the scanned result records reaches a wrap boundary.
  The p. 10 even-powers label wraps in the printed source layout, so the
  fixture joins it into one source line. The adapted p. 14 READ example
  exercises the Linux wrap after field five. The exact May column grid,
  wrap rule and padding bytes remain open.
- **Records and labels.** Linux writes LF, with one LF for each blank
  PRINT and no zone padding at the end of a record. In the p. 22 result
  the first numeric line immediately follows the heading, although
  line 6 is a blank PRINT. The CLI emits that blank record. The p. 23
  listing has an extra space before `0` in the label that the result
  excerpt lacks. The CLI preserves the label from the listing. The
  scan cannot establish the output control bytes. Prompts, user and
  problem identifiers, source echoes and elapsed time are terminal
  metadata and are omitted by the saved-file command. Label case is
  preserved on Linux. The May teletype is described as uppercase.
- **Source glyphs.** The transcriptions use UTF-8 `↑` for power and
  Linux also accepts `^`. The p. 12 table shows `<=` and `>=`. The
  inequality entry is heavily overprinted and remains unresolved.
  Linux accepts October's `<>` and the Unicode alias `≠`. The blot
  at quadratic line 50 is read as equality because its destination
  prints the repeated root, which requires a zero discriminant. The
  scan of line 160 on p. 23 shows a less-than sign with a stray mark
  underneath. The fixture uses `<`. Successive halvings of .5 cannot
  hit .0001 exactly, so the output alone cannot distinguish `<` and
  `<=` on that line.

[PRINT tutorial, pp. 7–8](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=6)
· [Comparison table, pp. 11–12](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=8)
· [Terminal instructions, pp. 16–18](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=10)
· [Worked output, pp. 21–23](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=13)

## Batch 11 interactive session

Start the editor with `basic session` in the directory where you want
to keep saved programs. Type `HELLO` to begin or to switch to a new
problem. The May exchange asks for the user number, problem number,
system and whether to type a new program or retrieve a saved one. The
p. 18 OLD example omits the system exchange. The Linux session accepts
`OLD` at either the system or the type prompt. A missing saved program
reports the file error and returns to `TYPE OR OLD--`. The user number
is six decimal digits. The problem number is one to six visible ASCII
characters with no spaces. Commands and problem numbers fold case.
[May manual, pp. 16–18](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=10)

For example, enter these lines after launching the editor. Each line is
submitted with RETURN. The session supplies the prompts in between.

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

| Input or event | Session behavior |
| --- | --- |
| RETURN | The May teletype submits a line on carriage return. Linux terminal Enter submits LF. Scripted input accepts LF or CRLF and submits only complete records. The terminal handles local echo and line editing. The May back-arrow and ALT MODE describe keyboard editing before submission. |
| TYPE or OLD | A new buffer or a successful retrieval produces `READY.`, matching the May session display. |
| Numbered line | Enter new numbers in any order. Reenter a number with a statement to replace it, or enter the number alone to delete it. Leading zeros are accepted within the five-digit limit and identify the same line. LIST and SAVE preserve the typed text of the retained lines. |
| LIST | Print the buffer in increasing BASIC number order. The listing can include statements that will fail validation at RUN. |
| SAVE | Store the current numbered source. The May system stored programs under the user and problem identifiers for later OLD retrieval. Linux writes `USER-PROBLEM.bas` in the current directory, with the six user digits, uppercase problem name and percent escapes for filename-sensitive characters such as slash and percent. For example, `446425` and `M36-2` map to `446425-M36-2.bas`. A successful SAVE atomically replaces the previous file. Files remain on disk until removed. |
| RUN | Validate the entire buffer using the saved-file parser. A valid run prints the user number and problem name before the program records, then `TIME: N SECS.` and `READY.` on success. Linux reports elapsed wall time rounded to seconds. The manual describes computation time to the nearest second. Each RUN starts with fresh variables and DATA position. |
| Source or execution error | Print the location and diagnostic to stderr. After a RUN error, return to `READY.` with the buffer available for corrections. Runtime errors preserve earlier program output. |
| STOP during RUN | The May terminal command interrupts output after RETURN. Linux interrupts execution between BASIC instructions, preserves records already written and responds with `STOPPED` and `READY.`. The buffer stays available. |
| STOP at a prompt or EOF | Linux uses an idle STOP to end the session. EOF closes input and lets submitted commands finish. Scripts that want to exit with STOP after a RUN can wait for its `READY.` first. |

[May terminal commands and editing, pp. 16–20](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf#page=10)

The [session transcript tests](../cmd/basic/session_test.go) enter lines out
of order, recover from a malformed formula, replace and delete numbered
lines, list and save the buffer, and run it twice. The test compares both
program records byte for byte with `basic run 446425-M36-2.bas` and
checks the saved file itself. Additional cases retrieve it with OLD,
recover from a missing file, interrupt a live run with STOP, and exit
from READY. The saved-file command prints only the program records and
continues to report diagnostics on stderr.

## Batch 12 release audit

**Partial May 1964 release.** The [compatibility guide](compatibility.md) lists the
14 statements in the reconstructed inventory, all ten named built-ins,
the session commands and the acceptance programs. The May and October
sources support the edition boundaries in that list.
[May draft](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf)
· [October manual](https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf)

The release candidate was captured in a temporary Git repository,
including the Batch 10 and 11 changes from the working tree. Each
toolchain started from a separate clean checkout of that snapshot.
On Linux amd64, Go 1.22.12 and Go 1.27.0 both passed `go test ./...`,
`go vet ./...` and `go build -o ./basic ./cmd/basic`. Both binaries
produced `" 15.\n"` and `" 9.\n"` in the Batch 4 smoke checks, with
empty stderr. Each binary also ran the 24 runnable fixtures and
rejected both invalid fixtures. The worked programs and corrected
manual listing matched their recorded Linux output. In each binary's
session smoke test, both interactive runs and the run of the saved
file produced exactly `" 7.\n"`.

| Batch | Release audit |
| --- | --- |
| 1 | The surviving edition and fixtures are documented. Exact May comparison and PRINT evidence remains open. |
| 2 | Numbered parser, validation and source locations pass the regression suite. |
| 3 | Scalar execution and the Linux output contract pass. Historical arithmetic and formatting approximations are recorded. |
| 4 | Branches, loops and both summation smoke programs pass. |
| 5 | READ ordering, limits, repeat runs and exhaustion pass. Partial-READ behavior remains a documented host choice. |
| 6 | Mathematical functions and DEF pass, including the independent logarithm calculation. Exact May INT and RND rules are tracked in Batch 9. |
| 7 | Indexed operations and DIM pass with October rules. Direct May syntax, dimensions and limits remain unverified. |
| 8 | GOSUB and RETURN pass with September–October rules. May call, return and nesting rules remain unverified. |
| 9 | The reconstructed statement inventory and October INT and RND behavior pass CLI tests. Direct May evidence for the Part II inventory and the two built-ins is missing. |
| 10 | All worked and tutorial listings and the isolated errors pass their recorded checks. Exact PRINT layout, the initial quadratic blank record and the overprinted inequality glyph remain open. |
| 11 | Editing, save and OLD retrieval, repeated RUN, error recovery, STOP and saved-file parity pass transcript checks. |

The completion criteria for a fully verified May release are still
open. See the [archival leads](#remaining-source-work) and the
[historical formatting comparison](#output-and-formatting-differences).
