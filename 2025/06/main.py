cols = []

with open("input.txt", "r") as file:
    row_idx = 0
    for row in file:
        col_idx = 0
        for col in row.split():
            if row_idx == 0:
                cols.append([])
            cols[col_idx].append(col)
            
            col_idx += 1

        row_idx += 1


res = 0

for col in cols:
    numbers = []
    col_res = 0
    for row in col:
        match row:
            case "+":
                for number in numbers:
                    col_res += number
            case "*":
                for number in numbers:
                    if col_res == 0:
                        col_res += number
                    else:
                        col_res *= number
            case _:
                numbers.append(int(row))

    res += col_res

print(f"result {res}")





