import sympy as sp

def parseCoordinate(token):
    x_str, y_str = token.split(",")
    return int(x_str), int(y_str)


def readFile(fileName):
    known_x = dict()
    known_y = dict()
    relatives = []
    halfways = []

    with open(fileName, "r") as f:
        for line in f:
            fields = line.split()
            if fields[2] == "at":
                x, y = parseCoordinate(fields[3])
                sym = sp.Symbol(fields[0])
                known_x[sym] = x
                known_y[sym] = y
            elif fields[3] == "from":
                dx, dy = parseCoordinate(fields[2])
                relatives.append((fields[0], dx, dy, fields[4]))
            elif fields[2] == "between":
                halfways.append((fields[0], fields[3], fields[5]))

    return known_x, known_y, relatives, halfways


def solve_axis(known, relatives, halfways, axis):
    equations = []

    # first, known coordinates
    for sym, val in known.items():
        equations.append(sp.Eq(sym, val))

    # then, relative rules: name - relative_to = delta
    for name, dx, dy, rel_to in relatives:
        delta = dx if axis == "x" else dy
        equations.append(sp.Eq(sp.Symbol(name) - sp.Symbol(rel_to), delta))

    # then, halfway rules: mid = (a + b) / 2
    for mid, a, b in halfways:
        mid_sym = sp.Symbol(mid)
        a_sym = sp.Symbol(a)
        b_sym = sp.Symbol(b)
        equations.append(sp.Eq(mid_sym, (a_sym + b_sym) / 2))

    # solve the system
    solution = sp.solve(equations, dict=True)
    if not solution:
        return {}

    # get the integer solutions ignoring all variables that are still free
    solved_ints = {}
    for sym, expr in solution[0].items():
        if expr.is_number and expr.is_Integer:
            solved_ints[str(sym)] = int(expr)

    return solved_ints


known_x, known_y, relatives, halfways = readFile("input.txt")

# solve for all the xs and ys of coordinates
xs = solve_axis(known_x, relatives, halfways, "x")
ys = solve_axis(known_y, relatives, halfways, "y")

# collect the results
resolved = {name: (xs[name], ys[name]) for name in xs.keys() & ys.keys()}

shovel = resolved.get("SHOVEL", (0, 0))
print(f"Part 1: ({shovel[0]}, {shovel[1]})")

x_pos = resolved.get("X", (0, 0))
print(f"Part 2: ({x_pos[0]}, {x_pos[1]})")

