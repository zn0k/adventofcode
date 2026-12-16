import sympy as sp


def parse_op(line):
    fields = line.split()
    op = fields[3]
    addend = int(fields[4] if fields[2] == "acc" else fields[2])
    if len(fields) > 5:
        return op, addend, fields[7], int(fields[8])
    return op, addend, None, None


program = []
with open("input.txt", "r") as f:
    for line in [l.strip() for l in f.readlines()]:
        if line:
            program.append(parse_op(line))

acc = 2026
for op, addend, cond, comp in program:
    if cond == ">":
        if acc <= comp:
            continue
    if cond == "<":
        if acc >= comp:
            continue
    if op == "+":
        acc = acc + addend
    if op == "-":
        acc = addend - acc

print(f"Part 1: {acc}")

