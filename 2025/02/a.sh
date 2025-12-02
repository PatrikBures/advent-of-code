#!/usr/bin/env bash

input_file="./input.txt"

input=$(cat "$input_file")

range_from=($(awk 'BEGIN { FS="-";RS="," } { print $1 }' <<< "$input"))
range_to=($(awk 'BEGIN { FS="-";RS="," } { print $2 }' <<< "$input"))

result=0

for idx in ${!range_from[@]}; do
    for i in $(seq ${range_from[$idx]} 1 ${range_to[$idx]}); do
        l=${#i}
        if (( $l % 2 != 0 )); then
            continue 
        fi
        d=$((l / 2))

        if [[ "${i:0:$d}" = "${i:$d:$l}" ]]; then
            ((result+=i))
            echo "$i"
        fi
    done

done

echo "result: $result"

