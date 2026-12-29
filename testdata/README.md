# BASIC fixtures

All local files use UTF-8 and LF with a final newline. The May references
use printed pages. Historical table layout and teletype records belong in
the accompanying notes. Credit historical transcripts as “Dartmouth BASIC
(May 1964) reimplementation.”

| Path | Provenance and changes | Expected result |
| --- | --- | --- |
| [transcriptions/assignment.bas](transcriptions/assignment.bas) | May pp. 1 and 4, assignment example. The printed table's instruction-number, operation and operand columns are joined with single spaces. Operand spelling is preserved. | One value, 5 |
| [adaptations/assignment.bas](adaptations/assignment.bas) | Runnable copy of the preceding transcription. Its entire token set already uses the Linux spellings. | One value, 5 |
| [original/sum.bas](original/sum.bas) | Original program from the implementation note, based on the May pp. 9–10 summation pattern. Uses 1 through 5 in place of the manual's fifth powers and prints only the sum. | Accumulator after line 30: 1, 3, 6, 10, 15. One printed value, 15. |
| [original/sum-step2.bas](original/sum-step2.bas) | Same program with `STEP 2` appended to line 20, following the May pp. 9–10 STEP example. | Accumulator after line 30: 1, 4, 9. One printed value, 9. |
| [transcriptions/logarithms.bas](transcriptions/logarithms.bas) | May p. 21, program 1. Uses the manual's forward call to `FNL` to average the base-ten logarithms of 1 through 100. | Two records, `AVERAGE OF 100 LOGS` and ` 1.5797`. |
| [invalid/end-before-print.bas](invalid/end-before-print.bas) | Original negative case derived from the assignment example by swapping PRINT and END. May pp. 4, 19–20. | Source error at physical line 2, BASIC 20. Empty stdout and status 1 under the Linux contract. |

Run the fixture integrity, parser, runtime and CLI tests with
`go test ./...`. The assignment adaptation produces `" 5.\n"`.
The summation fixtures each produce one record, `" 15.\n"` for
`sum.bas` and `" 9.\n"` for `sum-step2.bas`.
## May tutorial and worked listings

Printed source columns are joined with ordinary spaces. The UTF-8 up
arrow is retained where it appears as the power operator. The fixture
index uses the manual's printed page numbers. [May 1964 facsimile](https://www.dartmouth.edu/basicfifty/basicmanual_1964.pdf)

| Fixture | Source and changes | Expected result |
| --- | --- | --- |
| [print-variables.bas](transcriptions/print-variables.bas) and [print-formulas.bas](transcriptions/print-formulas.bas) | p. 7, complete versions using variables or formulas | −.123 and −.12269 in two columns |
| [sine-degrees-unlabeled.bas](transcriptions/sine-degrees-unlabeled.bas) and [sine-degrees.bas](transcriptions/sine-degrees.bas) | p. 8, original program and the extension that adds line 5 | .5, .866025, 1. in three columns |
| [fifth-powers.bas](transcriptions/fifth-powers.bas) | p. 9, sum through 100 | `1.71708 E11` |
| [exponential-table.bas](transcriptions/exponential-table.bas) | p. 9, EXP(X) for X from 0 to 20 | Header and 21 data rows |
| [fifth-powers-bound.bas](adaptations/fifth-powers-bound.bas) | p. 10, replace line 30 of the p. 9 sum with the formula bound. Add assignments for X = 1, Y = 2 and Z = 3 | Sum through 6 is 12201. The p. 9 label is carried over |
| [logarithm-table.bas](transcriptions/logarithm-table.bas) | p. 10, LOG(X) for X from 1 to 2 in hundredths | Header and 101 data rows |
| [fifth-powers-even.bas](transcriptions/fifth-powers-even.bas) | p. 10, STEP 2. Join the wrapped source label with a space | `8.84167 E10` |
| [sine-maximum.bas](transcriptions/sine-maximum.bas) | p. 12, readings `X0` and `<=` follow the explanation and comparison table | X0 = 1.57 and M displays as 1. |
| [def-polynomial.bas](adaptations/def-polynomial.bas) | p. 13, number the given DEF FNC and add a call with X = −2, PRINT and END | 2.6, using the magnitude for power |
| [def-degrees-and-logs.bas](adaptations/def-degrees-and-logs.bas) | p. 13, extend the three-line program prefix with calls in PRINT and an END | .5 and 2. |
| [read-across-data.bas](adaptations/read-across-data.bas) | p. 14, add a PRINT and END to the four numbered READ and DATA lines | 1 through 7, with the sixth field starting a new record |
| [read-pairs.bas](adaptations/read-pairs.bas) | p. 15, fill the omitted loop body with PRINT | A and B remain 1 and 2 as C and D take the pairs (1, 2), (3, 3) and (4, −2) |
| [data-polynomial.bas](transcriptions/data-polynomial.bas) | p. 15, five inputs in a data-driven polynomial loop | Five rows, then successful DATA exhaustion |
| [manual-errors.bas](invalid/manual-errors.bas) and [manual-corrected.bas](transcriptions/manual-corrected.bas) | pp. 19–20, the bad program and the corrected listing. The Go tests also restore each error individually | Bad source exits with status 1 before any output. The corrected file prints a comparison label and two OK records |
| [quadratic.bas](adaptations/quadratic.bas) | pp. 21–22, join the two pages and use `=` for the blotted relation in line 50. Keep both blank PRINT statements and the labels from the source | Distinct real roots 3 and −1, repeated root 2 and complex roots with real part 0 and imaginary magnitude 1.41421 |
| [subdivision.bas](transcriptions/subdivision.bas) and [subdivision-exp.bas](adaptations/subdivision-exp.bas) | p. 23, read line 160 as `<`. The adaptation uses the manual's replacement line 30, which references global X | `.837585` and `.693176` |

The numbered assignment on p. 4 is the runnable form of the p. 1
preface example. The manual also uses isolated syntax and formula
illustrations and schematic GO TO and IF fragments on pp. 5–7 and 11.
Session commands and the page 20 edit sequence are covered by Batch 11.
See the [Batch 10 evidence](../docs/evidence.md#batch-10-historical-compatibility)
for the scan comparison and exact Linux diagnostic behavior.
