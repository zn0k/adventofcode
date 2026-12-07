import sys
import math
import networkx as nx

# create a graph
G = nx.Graph()
with open(sys.argv[1], "r") as f: 
    # step through the lines
    for l in [l.strip() for l in f.readlines()]:
        # for each line, split it into the source node and its neighbor target nodes
        s, ts = l.split("-")
        # conver to integers
        s = int(s)
        # split up the neighbor target nodes
        for t in [int(t) for t in ts.split(",")]:
            # add that edge to the graph
            G.add_edge(s, t)

# part 1 is just the centroid (node with minimum median distance to all others nodes)
# of that graph
print(f"Part 1: {nx.centroid(G)[0]}")

# find the corners, they have a degree of 2
corners = [n for n, d in G.degree() if d == 2]
# calculate the side length of the square
side = int(math.isqrt(len(G.nodes)))

# pick a corner
corner = corners[0]

# map coordinates to nodes
# corner is at (0, 0), its two neighbors are at (1,0) and (0, 1)
c2n = {
    (0, 0): corner,
    (0, 1): list(G.neighbors(corner))[0],
    (1, 0): list(G.neighbors(corner))[1],
}

# keep track of placed nodes
placed = set(c2n.values())

# fill the top row
for c in range(2, side):
    # candidates for column c are neighbors of column c's left neighbor
    # that have not been placed yet, are not even further left, and 
    # have a degree of 3 or 2 (i.e., are on an edge of the quare)
    candidates = [n for n in G.neighbors(c2n[(0, c - 1)]) if n not in placed and n != c2n[(0, c - 2)] and G.degree(n) < 4]
    # only one such candidate exists, add it to the lookup and remember it
    c2n[(0, c)] = candidates[0]
    placed.add(candidates[0])

# fill left column
# same idea as the top row, just on another axis
for r in range(2, side):
    candidates = [n for n in G.neighbors(c2n[(r - 1, 0)]) if n not in placed and n != c2n[(r - 2, 0)] and G.degree(n) < 4]
    c2n[(r, 0)] = candidates[0]
    placed.add(candidates[0])

# sweep row by row for remaining (r, c)
for r in range(1, side):
    for c in range(1, side):
        # look up the node above
        above = c2n[(r - 1, c)]
        # look up the node to the left
        left = c2n[(r, c - 1)]
        # figure out which edges they share 
        shared = [n for n in G.neighbors(above) if n not in placed and G.has_edge(left, n)]
        # and record that coordinate for that node
        c2n[(r, c)] = shared[0]
        placed.add(shared[0])

# reverse lookup, node id to coordinate
n2c = {n: c for c, n in c2n.items()}

# what we have is some symmetry of the target grid projected on
# the coordinate system. it can be rotated 90/180/270 degrees
# and it can be flipped
# this function transforms a coordinate (r, c) by rotating it
# 90 degrees n times, flipping it if needed
def transform(p, n, flipped, side_length):
    # unpack the point into row and column
    r, c = p
    for _ in range(n):
        # rotate 90 degrees as often as needed
        r, c = c, side_length - 1 - r
    if flipped:
        # flip if needed
        c = side_length - 1 - c
    return r, c

# anchor points from the puzzle
anchors = {
    1: (47, 30),
    2: (29, 59),
    3: (56, 35),
}

p2026 = None
# try all possible transformations
# up to four rotations by 90 degrees
for n in range(4):
    found = False
    # each of them can be flipped
    for flipped in [False, True]:
        # transform p1 accordingly
        r1, c1 = transform(n2c[1], n, flipped, side)
        # get dx and dy
        dx = anchors[1][0] - r1
        dy = anchors[1][1] - c1
        found = True

        # check that transformation against all of the given points
        for node_id, (target_x, target_y) in anchors.items():
            rt, ct = transform(n2c[node_id], n, flipped, side)
            if (rt + dx, ct + dy) != (target_x, target_y):
                # doesn't work, bail
                found = False
                break

        if found:
            # transformation checked out against p1, p2, and p3
            # apply it to p2026
            rt, ct = transform(n2c[2026], n, flipped, side)
            p2026 = (rt + dx, ct + dy)
            # and break, don't need to check other transformations
            break

    if found:
        break

print(f"Part 2: {p2026}")