
function Main()
    local f = io.open("input.txt")
    if f == nil then
        error("error reading input file")
    end

    local cords = {}

    io.input(f)

    local line_num = 1
    for line in io.lines() do

        local cord = {}

        for x, y in string.gmatch(line, "(%d+),(%d+)") do
            cord.x = tonumber(x)
            cord.y = tonumber(y)
        end

        cords[line_num] = cord

        line_num = line_num + 1
    end

    local largest_area = 0

    for idx, cord1 in ipairs(cords) do
        for idx, cord2 in ipairs(cords) do
            local cord1x = false
            local cord1y = false

            if cord1.x > cord2.x then
                cord1x = true
            end

            if cord1.y > cord2.y then
                cord1y = true
            end

            local w
            local l
            if cord1x then
                w = cord1.x - cord2.x
            else
                w = cord2.x - cord1.x
            end

            if cord1y then
                l = cord1.y - cord2.y
            else
                l = cord2.y - cord1.y
            end

            local area = (w+1) * (l+1)

            print(string.format("x%dy%d, x%dy%d w%d * l%d = %d", cord1.x, cord1.y, cord2.x, cord2.y, w, l, area))

            if area > largest_area then
                largest_area = area
            end

        end
    end

    print("largest rectangle:", largest_area)

end

Main()


