import random
grid = []
sl = 11
assert sl % 2 == 1
ns = list(range(sl*sl))
for i in range(sl):
    row = []
    for j in range(sl):
        k = random.randint(0, len(ns)-1)
        v = ns.pop(k)
        row.append(v)
    grid.append(row)
    print(row)

dirs = [
    (-1,  0),
    ( 1,  0),
    ( 0,  1),
    ( 0, -1),
]


connections = dict()
for i in range(sl):
    for j in range(sl):
        source = grid[i][j]
        if source not in connections:
            connections[source] = list()
        for di, dj in dirs:
            k = i + di
            l = j + dj

            if (k >= 0) and (k < sl) and (l >= 0) and (l < sl):
                connection = grid[k][l]
                connections[source].append(connection)


lines = []
for node, nbrs in connections.items():
    line = f'{node}-' + ','.join(f'{nbr}' for nbr in nbrs) + '\n'
    print(line, end='')
    lines.append(line)

with open(f'test_{sl}.txt', 'w') as f:
    f.writelines(lines)

answer = grid[sl//2][sl//2]
print(f'answer = {answer}')




