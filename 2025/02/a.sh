#!/usr/bin/env bash

input_file="./input.txt"

input=$(cat "$input_file")

range_from=($(awk 'BEGIN { FS="-";RS="," } { print $1 }' <<< "$input"))
range_to=($(awk 'BEGIN { FS="-";RS="," } { print $2 }' <<< "$input"))

result=0

for idx in ${!range_from[@]}; do
    for num in $(seq ${range_from[$idx]} 1 ${range_to[$idx]}); do
        l=${#num}

        if [[ $l -eq 1 ]]; then 
            echo "skipped: $num"
            continue 
        fi

        first_digit="${num:0:1}"
        sequence=""

        if [[ "$first_digit" = "${num:1:1}" ]]; then
            sequence="$first_digit"
        else
            for ((i=1; i<$l; i++)); do
                prev_digit=${num:$((i-1)):1}
                cur_digit=${num:$i:1}

                # echo "prev digit: $prev_digit"
                # echo "cur digit:  $cur_digit"
                # echo "number:     $num"

                if (( cur_digit != prev_digit + 1)); then
                    break
                fi
                sequence="$sequence$cur_digit"
            done

            if [[ "${#sequence}" = 1 ]]; then
                continue 
            fi
            if [[ -z "$sequence" ]]; then
                continue 
            fi
            # echo "new seq: $sequence"
        fi

        if [[ -z "$sequence" ]]; then
            continue 
        fi

        sequence_len=${#sequence}
        a=$(( sequence_len % l ))
        if (( a != 0)) && (( sequence_len != 1)); then
            continue 
        fi
        sequence_qty=$((l / sequence_len))
        want=""
        for ((i=0; i<$sequence_qty; i++)); do
            want="$want$sequence"
        done

        if [[ "$want" != "$num" ]]; then
            continue 
        fi

        echo "$num"
    done

done

echo "result: $result"

