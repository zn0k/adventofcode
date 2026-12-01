import sys
from collections import Counter

# read in numbers
with open(sys.argv[1], "r") as f: 
  nums = [int(l.strip()) for l in f.readlines()]

# count item occurrences, sorted by most common
counts = Counter(nums).most_common()

# get the product of the first elements of a list of tuples
def prod(nums):
    p = 1
    for num, _ in nums:
        p *= num
    return p

# get the products of the top 3 and bottom 3
part1 = prod(counts[0:3])
part2 = prod(counts[:-4:-1])
print(f"Part 1: {part1}\nPart 2: {part2}")