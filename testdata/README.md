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
| [invalid/end-before-print.bas](invalid/end-before-print.bas) | Original negative case derived from the assignment example by swapping PRINT and END. May pp. 3, 19–20. | Source error at physical line 2, BASIC 20. Empty stdout and status 1 under the Linux contract. |

The expected values above are numeric. Byte-level PRINT expectations
belong to the output-formatting batch. The fixture integrity regression
runs with `GO111MODULE=off go test .` before the module exists. Batch 4 will
execute both summation programs with the interpreter.
