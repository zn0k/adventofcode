import sys
from collections import deque

# read in numbers
with open(sys.argv[1], "r") as f: 
  program = f.readlines()[0].strip()

# make the waypoints a double ended queue that's easy to shift

def measure(p):
    waypoints = deque("roygbv")
    total = 0
    for x in p:
        # build the string from the waypoints
        s = "".join(waypoints) 
        # repeat it in case we need to go to the letter we're on
        s += s
        # find the distance
        dist = s.find(x, 1)
        # tally it
        total += dist
        # and move to the next waypoint
        waypoints.rotate(dist * -1)
    return total

print(f"Part 1: {measure(program)}")

# order for furthest away waypoints
order = "rvbgyo"
new_program = ""
# build a new program re-arranging its components in that order
for x in order:
    new_program += x * program.count(x)

# and measure it
print(f"Part 2: {measure(new_program)}")