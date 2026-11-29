# Skip 2, stop at 5, and print 1, 3, 4 on separate lines.
i = 0
while i < 10:
    i = i + 1
    if i == 2:
        continue
    if i == 5:
        break
    print(i)

# The else block runs when the condition becomes false.
remaining = 2
while remaining:
    remaining = remaining - 1
else:
    print("done")
