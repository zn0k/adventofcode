import networkx as nx

regions = []
with open("input.txt", "r") as f:
    content = f.read()
    blocks = content.split("\n\n")
    for block in blocks:
        lines = block.split("\n")
        region = []
        for line in lines:
            region.append([char for char in line])
        regions.append(region)

graphs = []
for region in regions:
    G = nx.Graph()
    shelters = []
    robots = []
    for y in range(len(region)):
        for x in range(len(region[y])):
            cell = region[y][x]
            if cell == '#':
                continue
            if cell == 'S':
                shelters.append((x, y))
            if cell == '@':
                robots.append((x, y))
            for dx, dy in [(0, 1), (0, -1), (-1, 0), (1, 0)]:
                if x + dx >= 0 and x + dx < len(region[y]) and y + dy >= 0 and y + dy < len(region):
                    if region[y + dy][x + dx] == '#':
                        continue
                    G.add_edge((x, y), (x + dx, y + dy))
    graphs.append((G, shelters, robots))

part1 = 1
for G, shelters, robots in graphs:
    region_path_length = 0
    for r in robots:
        for s in shelters:
            if nx.has_path(G, r, s):
                length = nx.shortest_path_length(G, r, s)
                region_path_length += nx.shortest_path_length(G, r, s)
    part1 *= region_path_length

print(f"Part 1: {part1}")

