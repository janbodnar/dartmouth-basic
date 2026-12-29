# 25 Dartmouth BASIC examples

These original programs run with the interpreter in this repository.
Build from the repository root, copy any one BASIC block into
`example.bas`, and run it.

```sh
go build -o ./basic ./cmd/basic
./basic run example.bas
```

The output blocks show the interpreter's actual spacing. The final four
examples use provisional October-era behavior for `RND`, arrays,
subroutines and remarks. See the [coverage notes](compatibility.md#coverage-by-edition)
for the edition boundaries.

## Everyday calculations

### 1. Hello, Dartmouth

`PRINT` displays a quoted label. `END` is the highest-numbered instruction.

```basic
10 PRINT "HELLO, DARTMOUTH"
20 END
```

```text
HELLO, DARTMOUTH
```

### 2. Change due

Store the price and payment in scalar variables. A label immediately
followed by a formula prints both on the same line.

```basic
10 LET P = 7.25
20 LET C = 10
30 PRINT "CHANGE =" C - P
40 END
```

```text
CHANGE = 2.75
```

### 3. Fahrenheit to Celsius

Parentheses make sure the subtraction happens before the multiplication.

```basic
10 LET F = 77
20 LET C = (F - 32) * 5 / 9
30 PRINT "CELSIUS =" C
40 END
```

```text
CELSIUS = 25.
```

### 4. Minutes and seconds

Use `INT` to take the whole-minute part, then calculate the leftover seconds.
This interpreter follows the October truncation rule.

```basic
10 LET T = 367
20 LET M = INT(T / 60)
30 LET S = T - 60 * M
40 PRINT "MINUTES =" M
50 PRINT "SECONDS =" S
60 END
```

```text
MINUTES = 6.
SECONDS = 7.
```

### 5. Scientific notation in literals

`1.5E3` means 1500 and `2.5E-1` means .25. The expression computes the
distance in metres covered in a quarter of a second.

```basic
10 LET V = 1.5E3
20 LET T = 2.5E-1
30 PRINT "METRES =" V * T
40 END
```

```text
METRES = 375.
```

### 6. PRINT columns and a blank line

Commas advance to the next print column. A `PRINT` with no operands prints
one blank line.

```basic
10 PRINT "ITEMS", "TOTAL"
20 PRINT 3, 12.75
30 PRINT
40 PRINT "COMPLETE"
50 END
```

```text
ITEMS          TOTAL
 3.             12.75

COMPLETE
```

### 7. Powers of a negative number

Dartmouth BASIC exponentiation uses the magnitude of the base. Multiply
the negative variable by itself three times when the sign matters.

```basic
10 LET X = -2
20 PRINT "POWER =" X ^ 3
30 PRINT "PRODUCT =" X * X * X
40 END
```

```text
POWER = 8.
PRODUCT =-8.
```

## Branches and loops

### 8. Choose a shipping rate

`IF ... THEN` sends execution to a numbered instruction when the
comparison succeeds.

```basic
10 LET W = 4
20 IF W <= 2 THEN 50
30 PRINT "STANDARD RATE"
40 GO TO 60
50 PRINT "LIGHT PARCEL RATE"
60 END
```

```text
STANDARD RATE
```

### 9. Find the first multiple of seven

Advance a counter from 30 until division gives a whole quotient.

```basic
10 LET N = 30
20 LET Q = INT(N / 7)
30 IF N = 7 * Q THEN 60
40 LET N = N + 1
50 GOTO 20
60 PRINT "FIRST MULTIPLE =" N
70 END
```

```text
FIRST MULTIPLE = 35.
```

### 10. Run lines in number order

The interpreter sorts saved instructions by number. The listing below
prints the first label before the second.

```basic
30 END
20 PRINT "SECOND"
10 PRINT "FIRST"
```

```text
FIRST
SECOND
```

### 11. Sum the odd numbers

`STEP 2` visits 1, 3, 5, 7 and 9.

```basic
10 LET S = 0
20 FOR N = 1 TO 9 STEP 2
30 LET S = S + N
40 NEXT N
50 PRINT "SUM =" S
60 END
```

```text
SUM = 25.
```

### 12. Count down by three

A negative `STEP` descends toward the lower bound. This uses the
interpreter's October-based loop rules.

```basic
10 FOR N = 9 TO 0 STEP -3
20 PRINT N
30 NEXT N
40 PRINT "LIFTOFF"
50 END
```

```text
 9.
 6.
 3.
 0.
LIFTOFF
```

### 13. Nest two loops

Use a distinct counter for each loop. The inner loop visits three
columns for every row of the outer loop.

```basic
10 FOR R = 1 TO 2
20 FOR C = 1 TO 3
30 PRINT R, C, R * C
40 NEXT C
50 NEXT R
60 END
```

```text
 1.             1.             1.
 1.             2.             2.
 1.             3.             3.
 2.             1.             2.
 2.             2.             4.
 2.             3.             6.
```

### 14. Calculate a factorial

Initialize a running product to 1, then multiply by each integer from 2
through 6.

```basic
10 LET P = 1
20 FOR N = 2 TO 6
30 LET P = P * N
40 NEXT N
50 PRINT "6 FACTORIAL =" P
60 END
```

```text
6 FACTORIAL = 720.
```

## Data and functions

### 15. Read across DATA lines

One `READ` can draw from several `DATA` statements. The third value
comes from line 50.

```basic
10 READ L, W, H
20 PRINT "VOLUME =" L * W * H
30 GO TO 60
40 DATA 4, 3
50 DATA 2
60 END
```

```text
VOLUME = 24.
```

### 16. Process every reading

Repeated `READ` stops the program successfully when an entire read
starts after the last value has been consumed.

```basic
10 READ V
20 PRINT "DOUBLE =" 2 * V
30 GO TO 10
40 DATA 4, -2, 7.5
50 END
```

```text
DOUBLE = 8.
DOUBLE =-4.
DOUBLE = 15.
```

### 17. Average a counted list

The first data value gives the number of readings to average.

```basic
10 READ N
20 LET S = 0
30 FOR I = 1 TO N
40 READ V
50 LET S = S + V
60 NEXT I
70 PRINT "AVERAGE =" S / N
80 DATA 4, 4, 8, 12, 16
90 END
```

```text
AVERAGE = 10.
```

### 18. Define a reusable price adjustment

A call can appear before its `DEF` line. The argument `X` is local to
the function body.

```basic
10 PRINT "FIRST PRICE =" FNP(8)
20 PRINT "SECOND PRICE =" FNP(12)
30 DEF FNP(X) = X * 1.25
40 END
```

```text
FIRST PRICE = 10.
SECOND PRICE = 15.
```

### 19. Work with angles in radians

`ATN(3/4)` gives the angle opposite the side of length 3 in a
3-4-5 triangle. The trigonometric functions take that angle in radians.

```basic
10 LET A = ATN(3 / 4)
20 PRINT "SINE =" SIN(A)
30 PRINT "COSINE =" COS(A)
40 PRINT "TANGENT =" TAN(A)
50 END
```

```text
SINE = .6
COSINE = .8
TANGENT = .75
```

### 20. Recover a value with EXP and LOG

`LOG` gives the natural logarithm. `EXP(2 * LOG(X))` computes the
square of a positive value.

```basic
10 LET X = 3
20 PRINT "SQUARE =" EXP(2 * LOG(X))
30 END
```

```text
SQUARE = 9.
```

### 21. Measure a gap and a distance

`ABS` gives the unsigned difference between two positions. `SQR`
turns the sum of squared offsets into a straight-line distance.

```basic
10 LET X = -3
20 LET Y = 4
30 PRINT "GAP =" ABS(X - Y)
40 PRINT "DISTANCE =" SQR(X * X + Y * Y)
50 END
```

```text
GAP = 7.
DISTANCE = 5.
```

## October-era features

### 22. Roll a six-sided die

`RND` draws a value in `[0, 1)` and ignores its argument.
`INT(6 * RND(0)) + 1` maps that interval to face numbers 1 through 6.
The output below is repeatable in this interpreter.

```basic
10 FOR I = 1 TO 4
20 LET D = INT(6 * RND(0)) + 1
30 PRINT "ROLL =" D
40 NEXT I
50 END
```

```text
ROLL = 6.
ROLL = 6.
ROLL = 3.
ROLL = 3.
```

### 23. Reverse a list

`DIM A(3)` allocates four elements, indexed from 0 through 3. Fill the
array from `DATA`, then print its elements in reverse order.

```basic
10 DIM A(3)
20 FOR I = 0 TO 3
30 READ A(I)
40 NEXT I
50 FOR I = 3 TO 0 STEP -1
60 PRINT A(I)
70 NEXT I
80 DATA 12, 7, 9, 4
90 END
```

```text
 4.
 9.
 7.
 12.
```

### 24. Total the rows of a table

A two-dimensional array stores a value for each row and column.
`DIM A(1, 2)` provides two rows and three columns, both zero-based.

```basic
10 DIM A(1, 2)
20 FOR R = 0 TO 1
30 LET S = 0
40 FOR C = 0 TO 2
50 READ A(R, C)
60 LET S = S + A(R, C)
70 NEXT C
80 PRINT "ROW TOTAL =" S
90 NEXT R
100 DATA 4, 2, 3, 6, 1, 5
110 END
```

```text
ROW TOTAL = 9.
ROW TOTAL = 12.
```

### 25. Reuse a subroutine

`GOSUB` saves the next instruction as a return point. Each call sets
the inputs in shared variables. `REM` labels the subroutine for readers.

```basic
10 LET L = 3
20 LET W = 4
30 GOSUB 100
40 LET L = 6
50 LET W = 5
60 GOSUB 100
70 GO TO 140
100 REM PRINT THE PERIMETER OF A RECTANGLE
110 PRINT "PERIMETER =" 2 * (L + W)
120 RETURN
140 END
```

```text
PERIMETER = 14.
PERIMETER = 22.
```
