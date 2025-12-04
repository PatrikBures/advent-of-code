Total = 0
DigitQty = 2

F = io.open("input.txt", "r")

if F == nil then
    error("failed reading file")
end

io.input(F)

local line_num = 1
for line in io.lines() do
    local digits = {}

    for char in line:gmatch("%d") do
        table.insert(digits, tonumber(char))
    end

    local current_largest_number = 0
    for i = 1, #digits - 1 do
        for j = i + 1, #digits do
            local num = (digits[i] * 10) + digits[j]
            if num > current_largest_number then
                current_largest_number = num
            end
        end
    end

    print(string.format("Line %d: %s - Max Joltage %d", line_num, line, current_largest_number))

    Total = Total + current_largest_number

    line_num = line_num + 1
end

io.close(F)

print("totat: ", Total)
