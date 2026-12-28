# BASIC fixtures

All local files use UTF-8 and LF with a final newline. The May references
use printed pages. Historical table layout and teletype records belong in
the accompanying notes. Credit historical transcripts as “Dartmouth BASIC
(May 1964) reimplementation.”

| Path | Provenance and changes | Expected result |
| --- | --- | --- |
| [transcriptions/assignment.bas](transcriptions/assignment.bas) | May p. 3, assignment example. The printed table's instruction-number, operation and operand columns are joined with single spaces. Operand spelling is preserved. | One value, 5 |
| [adaptations/assignment.bas](adaptations/assignment.bas) | Runnable copy of the preceding transcription. Its entire token set already uses the Linux spellings. | One value, 5 |
| [original/sum.bas](original/sum.bas) | Original program from the implementation note, based on the May pp. 9–10 summation pattern. Uses 1 through 5 in place of the manual's fifth powers and prints only the sum. | Accumulator after line 30: 1, 3, 6, 10, 15. One printed value, 15. |
| [original/sum-step2.bas](original/sum-step2.bas) | Same program with `STEP 2` appended to line 20, following the May pp. 9–10 STEP example. | Accumulator after line 30: 1, 4, 9. One printed value, 9. |
| [transcriptions/logarithms.bas](transcriptions/logarithms.bas) | May p. 21, program 1. Uses the manual's forward call to `FNL` to average the base-ten logarithms of 1 through 100. | Two records, `AVERAGE OF 100 LOGS` and ` 1.5797`. |
| [invalid/end-before-print.bas](invalid/end-before-print.bas) | Original negative case derived from the assignment example by swapping PRINT and END. May pp. 3, 19–20. | Source error at physical line 2, BASIC 20. Empty stdout and status 1 under the Linux contract. |

Run the fixture integrity, parser, runtime and CLI tests with
`go test ./...`. The assignment adaptation produces `" 5.\n"`.
The summation fixtures each produce one record, `" 15.\n"` for
`sum.bas` and `" 9.\n"` for `sum-step2.bas`.
