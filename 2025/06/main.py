import re

ROW_QTY = 5

seperator = []
end = []
for i in range(ROW_QTY):
    seperator.append(" ")
    end.append("\n")

cols = []
lines =  []

with open("input.txt", "r") as file:
    row_idx = 0
    for line in file:
        lines.append(line)

for i in range(ROW_QTY):
    line = lines[i]
    col_idx = 0
    for char in line:
        if i == 0:
            cols.append([])
        cols[col_idx].append(char)
        col_idx +=  1

final_result = 0
nums = []
operator = ""
for col in cols:
    if col == seperator or col == end:
        result = 0
        match operator:
            case "*":
                num_idx = 0
                for num in nums:
                    if num_idx == 0:
                        result = num
                    else:
                        result *= num

                    num_idx += 1

            case "+":
                for num in nums:
                    result += num
        print(nums, operator, " = ", result)

        final_result += result

        nums = []
        operator = ""

        continue

    if col[ROW_QTY-1] != " ":
        operator = col[ROW_QTY-1]

    num_str = ""
    for i in range(ROW_QTY-1):
        char = col[i]

        if char != " ":
            num_str += char

    nums.append(int(num_str))



print("final result:", final_result)
