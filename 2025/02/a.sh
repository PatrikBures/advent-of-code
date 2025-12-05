#!/usr/bin/env bash

input_file="./input.txt"

input=$(cat "$input_file")

range_from=($(awk 'BEGIN { FS="-";RS="," } { print $1 }' <<< "$input"))
range_to=($(awk 'BEGIN { FS="-";RS="," } { print $2 }' <<< "$input"))

result=0
regex="^(.+)\1+$"

for idx in ${!range_from[@]}; do
    for num in $(seq ${range_from[$idx]} 1 ${range_to[$idx]}); do
        if [[ "$num" =~ $regex ]]; then
            echo $num
            ((result += num))
        fi
    done
done

echo "result: $result"

