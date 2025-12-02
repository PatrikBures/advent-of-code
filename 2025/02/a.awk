#!/usr/bin/env -S awk -f

BEGIN { 
    FS="-"
    RS=","
}
{ 
    printf("%d\t%d\n", $1, $2)
}
