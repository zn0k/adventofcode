import sys
from collections import Counter

# read in numbers
with open(sys.argv[1], "r") as f: 
  nums = [l.strip() for l in f.readlines()]

# count item occurrences
counts = Counter(nums)

# multiply the top 3
part1 = 1
for num, _ in counts.most_common(3):
    part1 *= int(num)
print(f"Part 1: {part1}")

# and the bottom 3
part2 = 1
for num, _ in counts.most_common()[:-4:-1]:
    part2 *= int(num)
print(f"Part 2: {part2}")
