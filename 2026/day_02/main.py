from collections import Counter

def solve_part_one(pattern, program):
    traveled = 0
    pos = 0
    for instruction in program:
        end = pattern.index(instruction)
        if end == pos:
            distance = len(pattern)
        else:
            distance = (end - pos) % len(pattern)
        traveled += distance
        pos = end
    print(traveled)

def solve_part_two(pattern, program):
    # distances list of lists: r {(r:6, o:1, ...)}
    dist = {}
    for a in pattern:
        dist[a] = {}
        for b in pattern:
            if a == b:
                dist[a][b] = len(pattern)
            else:
                dist[a][b] = (pattern.index(b) - pattern.index(a)) % len(pattern)

    current = 'r'
    traveled = 0
    left = Counter(program)

    for i in range(len(program)):
        available = [c for c in left if left[c] > 0]
        best = max(available, key=lambda c: dist[current][c])
        traveled += dist[current][best]
        current = best
        left[best] -= 1

    print(traveled)

def main():
    program = open("input.txt").read()
    solve_part_one("roygbv", "obbvb")
    solve_part_one("roygbv", program)
    solve_part_two("roygbv", "rybryb")
    solve_part_two("roygbv", program)

main()