# Dartmouth BASIC (May 1964) implementation note  

## Target  

Build a Linux command-line interpreter in Go for the BASIC taught at  
Dartmouth College in May 1964. Use it for ZetCode’s historical programming  
examples. Credit transcripts as “Dartmouth BASIC (May 1964) reimplementation.”  

The reference is the first instruction manual. Its date identifies the  
edition. Exact agreement with the system used on May 1 remains to be  
established. The first milestone runs saved programs. Interactive editing  
and a recreation of a time-sharing session can follow separately.  

## Historical sources and scope  

- [Dartmouth’s first BASIC instruction manual][manual] is the primary  
  source. Thomas E. Kurtz introduced the commemorative facsimile in 2000.  
  Page references here use the original printed pagination.  
- [Dartmouth’s historical account][history] gives the setting of the  
  first successful runs and the role of time-sharing.  
- The [October 1964 manual][october] is a later comparison source.  
  Record edition differences before using any later syntax or limits.  

The May manual describes 14 operations including END. Part I covers LET,  
PRINT, FOR, NEXT, GO TO, IF ... THEN, DEF, READ, DATA and END. It refers  
four further operations to Part II. The Dartmouth reprint reviewed here  
ends with the Part I examples. It also refers the reader to Part II for  
details of RND and INT.  

First locate a dated copy of Part II or equivalent contemporary evidence.  
Check arrays, subscripts, dimensions, subroutine calls and returns against  
that evidence. Record exactly which four operations were available. Keep  
later BASIC features such as interactive INPUT and string variables out  
of the May profile unless contemporary evidence supports them.  

For each rule, record the source, printed page, historical example, host  
decision and test. Check the scan when extracted text disagrees with a  
symbol or printed alignment. Track unresolved questions explicitly.  

## PDF copies and reuse

The October manual is included as a noncommercial reference. Its title
page permits reproduction for noncommercial use with credit to
Dartmouth College. Credit Dartmouth College Computation Center,
*A Manual for BASIC*, 1 October 1964, © Trustees of Dartmouth College.
[Local October PDF](dartmouth-basic-october-1964.pdf)
· [Source scan and copyright notice](https://modal-cdn.com/BASIC_Oct64.pdf#page=3)

The May commemorative facsimile is available from Dartmouth. Reuse
permission for this facsimile has not been verified.
[May facsimile][manual]

## First runnable milestone  

Build one executable from the repository root. Proposed Linux commands are  

```sh
go build -o ./basic ./cmd/basic
./basic run sum.bas
```

Use a text file with one numbered instruction per line. The suffix  
`.bas` is a project convention. The following original example adapts  
the summation pattern on printed pages 9–10.  

```basic
10 LET S = 0
20 FOR I = 1 TO 5
30 LET S = S + I
40 NEXT I
50 PRINT S
60 END
```

Check successive totals of 1, 3, 6, 10 and 15. Only the final value reaches  
PRINT. Establish the exact spaces, number spelling and line ending before  
freezing the expected record. In a separate test, change the step to 2  
and check that the sum of 1, 3 and 5 is 9.  

## Rules to settle early  

- **Instructions and names (pp. 3–6).** Instruction numbers run from 1  
  through 99999. Execute in numeric order and require END last. Variables  
  use one letter optionally followed by one digit. Check spaces, keyword  
  boundaries, duplicate numbers, line length and accepted characters.  
  Preserve physical file positions and BASIC instruction numbers.  
- **Arithmetic (pp. 4–6).** Check the nine-digit limit on numeric literals,  
  decimal points, E notation, unary signs, precedence and grouping.  
  Establish the internal precision, exponent range, rounding and failure  
  behavior independently of the input limit. Document any approximation.  
- **Teletype symbols.** The upward arrow denotes exponentiation. Verify  
  the printed comparison operators against the keyboard description.  
  Document Linux spellings such as a caret for the arrow. Keep original  
  glyphs in transcriptions and record substitutions in runnable copies.  
- **Mathematical functions.** Test SIN, COS and TAN in radians, ATN, EXP,  
  natural LOG, SQR and ABS. The manual takes the magnitude of the base  
  for exponentiation and the magnitude of the argument for SQR. Test a  
  negative variable raised to the third power against multiplying that  
  variable by itself three times. Verify INT on negative arguments and  
  the calling convention, range and sequence of RND separately.  
- **Output (pp. 7–8).** PRINT accepts numbers, formulas and quoted labels.  
  Determine comma spacing, column positions, wrapping, signs, significant  
  digits and exponential notation from surviving examples. Distinguish  
  program output from terminal prompts, echoed input and timing reports.  
- **Control flow (pp. 9–12).** Pair FOR and NEXT, trace nested loops,  
  and check STEP, expression bounds, entry tests and final index values.  
  Verify zero and negative increments before deciding their behavior.  
  Resolve GO TO and IF ... THEN destinations before execution.  
- **Definitions (p. 13).** Check function names, argument scope and  
  references to other variables. Collect DEF statements before execution.  
  The first published example calls a function defined later in the file.  
- **Data (pp. 14–15).** READ consumes numbers from DATA instructions in  
  the program. Preserve the cursor across branches and successive reads.  
  Test several DATA lines, the documented 200-value limit and exhaustion.  
  Check how the terminal reports exhaustion when a loop requests more data.  

## Runtime and terminal conventions  

Parse the whole file, collect definitions and data, resolve branch targets  
and pair loops. Execute with fresh variables, loop state and data position  
on every run. Put arithmetic, built-ins and teletype formatting behind  
small, independently testable Go routines.  

Use stdout for program output and stderr for diagnostics. Proposed exit  
codes are 0 for normal completion, 1 for source, execution or I/O errors  
and 2 for incorrect command usage. Document how historical stops map to  
these host conventions. Preserve earlier output on a later failure.  

The manual’s terminal instructions (pp. 16–20) describe entering, saving,  
listing, running and correcting a program. Keep session commands such as  
LIST, SAVE, RUN and STOP separate from numbered instructions. In a later  
interactive mode, test replacing a line and deleting it by entering its  
number alone. Explain the teletype RETURN key and the READY prompt.  

## Historical acceptance examples  

Use the three worked programs beginning on printed page 21. Preserve  
transcriptions, runnable adaptations, original examples and deliberately  
invalid programs separately. Record the source page and every change.  

1. Average the base-ten logarithms of 1 through 100. Independently compute  
   the sum of the logarithms divided by 100. The result is approximately  
   1.5797000365 and the manual displays `1.5797`. Check the forward DEF  
   reference and keep the system timing report outside program output.  
2. Solve the quadratic equations. Exercise distinct real roots, a repeated  
   root and a complex conjugate pair printed as real and imaginary parts.  
3. Find a root by interval subdivision. Repeat with the replacement  
   function from the manual. Compare the stopping rule and both displayed  
   approximations with the printed results.  

Reproduce the error examples on pp. 19–20. Test missing destinations,  
misplaced END, malformed formulas and data exhaustion. Keep expected  
terminal records in Go tests. Run each tutorial listing through the built  
CLI and compare spacing, diagnostics and exit status. Check repeated runs,  
failed writes and a clean Linux build with Go tests and vet.  

## Provisional work plan  

1. Establish the May evidence register, language inventory and host rules.  
2. Implement numbered source lines, scanning, parsing and diagnostics.  
3. Implement scalar arithmetic, LET, PRINT and END.  
4. Add branches, FOR and NEXT. Verify the summation program.  
5. Add READ, DATA and the documented exhaustion behavior.  
6. Implement built-ins and DEF. Verify the logarithm example.  
7. Implement the remaining verified May facilities and their runtime.  
8. Compare historical programs, audit coverage and publish documentation.  

Reassess the eight-batch estimate after identifying the Part II facilities.  
Report coverage by edition and feature, including unresolved behavior.  

[manual]: https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf  
[history]: https://www.dartmouth.edu/basicfifty/basic.html  
[october]: https://alandix.com/wp-content/uploads/2021/07/BASIC_Oct64.pdf  
