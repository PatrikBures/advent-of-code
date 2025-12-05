#!/usr/bin/env bash

input_file="./input.txt"

input=$(cat "$input_file")

range_from=($(awk 'BEGIN { FS="-";RS="," } { print $1 }' <<< "$input"))
range_to=($(awk 'BEGIN { FS="-";RS="," } { print $2 }' <<< "$input"))

result=0
possible_seq_lengths=(1 2 3 4 5)

for idx in ${!range_from[@]}; do

    for num in $(seq ${range_from[$idx]} 1 ${range_to[$idx]}); do

        for possible_seq in "${possible_seq_lengths[@]}"; do


            r=$(( ${#num} % possible_seq ))

            if [[ $r -eq 0 ]] ; then

                regex="^(${num:0:possible_seq}){2,}$"
                # echo "$regex"
                if [[ "$num" =~ $regex ]]; then
                    echo $num
                    ((result += num))
                    break 
                fi
            fi
        done
    done
done

echo "result: $result"

