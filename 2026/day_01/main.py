import math

def solve(input, reverse: bool=False):
    counts = {}
    for i in input:
        if i in counts:
            counts[i] += 1
        else:
            counts[i] = 1
    counts = sorted(counts, key=counts.get, reverse=reverse)
    print(math.prod(counts[:3]))

def main():
    example = list(map(int, open("input.txt")))
    input = list(map(int, open("input.txt")))
    solve(input, reverse=True)
    solve(input)

main()