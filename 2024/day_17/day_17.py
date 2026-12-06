import sys

test = True if len(sys.argv) == 2 and sys.argv[1] == "test" else False
filename = "input_test.txt" if test else "input.txt"

def parse_data(filename):
    with open(filename) as file:
        a = int(file.readline().split(':')[1].strip())
        b = int(file.readline().split(':')[1].strip())
        c = int(file.readline().split(':')[1].strip())
        file.readline()
        p = [int(x) for x in file.readline().split(':')[1].strip().split(',')]
    return a, b, c, p

def get_combo(op, a, b, c):
    if 0 <= op <= 3:
        return op
    elif op == 4:
        return a
    elif op == 5:
        return b
    elif op == 6:
        return c
    elif op == 7:
        print("op 7 found")
        return -1
    else:
        print("invalid operator found")
        return -1

def part_one(a, b, c, p):
    out = ""
    i = 0
    while i < len(p):
        code = p[i]
        operator = p[i+1]
        combo = get_combo(operator, a, b, c)
        print("code", code, "operator", operator, "combo", combo)
        if code == 0:
            a = a // pow(2, combo)
        if code == 1:
            b = b ^ operator
        if code == 2:
            b = combo % 8
        if code == 3:
            if a != 0:
                i = operator
                continue
        if code == 4:
            b = b ^ c
        if code == 5:
            out += str(combo % 8)
        if code == 6:
            b = a // pow(2, combo)
        if code == 7:
            c = a // pow(2, combo)
        i += 2

        print("A: ", a)
        print("B: ", b)
        print("C: ", c)
        print("Out:", out)
        print("-----")
    return ','.join(out)

def main():
    a, b, c, p = parse_data(filename)
    print("A: ", a)
    print("B: ", b)
    print("C: ", c)
    print("P: ", p)
    print("-----")
    print("#1 -> ", part_one(a, b, c, p))
main()