package main

import "core:slice"
import "core:strconv"
import "core:fmt"
import "core:strings"
import "core:bufio"
import "core:log"
import "core:os"


num :: struct{
    n: int, occ: int
}

main :: proc() {
    f, open_err := os.open("input.txt")
    if open_err != nil {
        fmt.eprintln(open_err)
        return
    }
    defer os.close(f)

    reader: bufio.Reader
    bufio.reader_init(&reader, os.to_stream(f))
    defer bufio.reader_destroy(&reader)

    nums := [dynamic]num{}
    defer delete(nums)

    loop: for {
        line, err := bufio.reader_read_string(&reader, '\n', context.temp_allocator)
        if len(line) > 0 {
            trimmed := strings.trim_right(line, "\r\n")
            n, ok := strconv.parse_int(trimmed)
            if !ok {
                fmt.eprintln(trimmed, "is not a number")
                return
            }
            for &i in nums {
                if i.n == n {
                    i.occ += 1
                    continue loop
                }
            }
            append(&nums, num{n = n, occ = 1})
        }
        if err == .EOF {
            break
        }
        if err != nil {
            log.fatal(err)
            return
        }
    }


    slice.sort_by_cmp(nums[:], proc(i, j: num) -> slice.Ordering { return slice.cmp(j.occ, i.occ) } )

    product : int = 1
    for i, idx in nums[:3] {
        fmt.printf("% 3d highest num is % 5d at % 5d occurances\n", idx+1, i.n, i.occ)
        product *= i.n
    }
    fmt.println("product:", product)

}

