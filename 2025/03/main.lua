local function has_value (tab, val)
    for index, value in ipairs(tab) do
        if value == val then
            return true
        end
    end

    return false
end

local function tab_digits_to_num (tab)
    local num = 0
    local a = 0
    for i = #tab, 1, -1 do
        local digit = tab[i]
        i = i - 1
        num = num + digit * 10^a
        a = a +1
    end

    return num
end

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
    local largest_number_tab = {}
    local indexes_taken = {}

    for char in line:gmatch("%d") do
        local num = tonumber(char)
        table.insert(digits, num)
    end

    for i = 1, DigitQty do
        table.insert(largest_number_tab, i, 0)
    end

    for i = 1, DigitQty do
        for x = 1, #digits - DigitQty + i do
            local digit = digits[x]
            if digit > largest_number_tab[i] and not has_value(indexes_taken, x) then
                print("in", i, "old num", largest_number_tab[i], "new num", digit)
                table.insert(indexes_taken, x)
                largest_number_tab[i] = digit
            end
        end
    end
    for i = 1, #indexes_taken do io.write(string.format("%d ", indexes_taken[i])) end
    print()

    local largest_number = tab_digits_to_num(largest_number_tab)
    Total = Total + largest_number

    io.write(line_num)
    io.write(" - ")
    for i = 1, #digits do io.write(digits[i]) end
    io.write(" - ")
    for i = 1, #largest_number_tab do io.write(largest_number_tab[i]) end
    io.write(" - ")
    io.write(largest_number)

    print()

    line_num = line_num + 1

end

io.close(F)

print("totat: ", Total)
