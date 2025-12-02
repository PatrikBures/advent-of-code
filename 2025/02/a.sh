#!/usr/bin/env bash

input_file="./input.txt"

input=$(cat "$input_file")

range_from=($(awk 'BEGIN { FS="-";RS="," } { print $1}' <<< "$input"))
range_to=($(awk 'BEGIN { FS="-";RS="," } { print $2}' <<< "$input"))

for idx in ${!range_from[@]}; do
    for i in seq ${range_from[$idx]} ${range_to[$idx]}; do
        echo "$i"
    done
    echo 
done

# echo "from"
# printf "%s\n" "${range_from[@]}"
# echo "to"
# printf "%s\n" "${range_to[@]}"
# echo "combined"
# printf "%s-%s\n" "${range_to[@]}" "${range_from[@]}"
