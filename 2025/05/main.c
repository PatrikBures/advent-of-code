#include <stdio.h>
#include <stdbool.h>
#include <stdlib.h>

typedef struct {
    long long from;
    long long to;
} Range;

int get_range_and_ingredient_count(const char* path, int *ranges_count, int *ingredient_count) {

    FILE *fp = fopen(path, "r");

    if (!fp) {
        perror("Failed to open input file");
        return 10;
    }

    char c;

    bool s = false;

    int count = 0;
    int char_count = 0;
    for (c = getc(fp); c != EOF; c = getc(fp)) {
        char_count++;
        if (c == '\n') {
            count++;
            if (char_count == 1) {
                s = true;
                char_count = 0;
                continue;
            }

            char_count = 0;

            if (s) {
                (*ingredient_count)++;
            }
            else {
                (*ranges_count)++;
            }
        }
    }
    printf("count: %d, ", count);

    fclose(fp);

    return 0;
}

int populate_ranges_and_ingredients (const char* path, Range ranges[], long long ingredients[]) {
    FILE *fp = fopen(path, "r");

    if (!fp) {
        perror("Failed to open input file");
        return 10;
    }

    char c;

    int range_idx = 0;
    int ing_idx = 0;
    int char_count = 0;

    bool is_ingredient_section = false;

    char number_str[32] = "";

    for (c = getc(fp); c != EOF; c = getc(fp)) {

        if (c == '-') {
            number_str[char_count] = '\0';
            ranges[range_idx].from = atoll(number_str);
            char_count = 0;
        } 
        else if (c == '\n') {
            if (char_count == 0) {
                is_ingredient_section = true;
                continue;
            }

            number_str[char_count] = '\0';

            if (!is_ingredient_section) {
                ranges[range_idx].to = atoll(number_str);
                range_idx++;
            } else {
                ingredients[ing_idx] = atoll(number_str);
                ing_idx++;
            }
            char_count = 0;
        }
        else {
            number_str[char_count] = c;
            char_count++;
        }
    }

    fclose(fp);

    return 0;
}


int main() {
    const char path[] = "input.txt";

    int ranges_count = 0, ingredient_count = 0;

    get_range_and_ingredient_count(path, &ranges_count, &ingredient_count);

    printf("ranges count: %d, ingredient_count: %d\n", ranges_count, ingredient_count);

    Range ranges[ranges_count];
    long long ingredient_numbers[ingredient_count];

    populate_ranges_and_ingredients(path, ranges, ingredient_numbers);

    // for (int i = 0; i < ranges_count; i++) {
    //     printf("idx: %d, from: %lld, to: %lld\n", i, ranges[i].from, ranges[i].to);
    // }

    int fresh_count = 0;

    for (int i = 0; i < ingredient_count; i++) {
        long long ing = ingredient_numbers[i];

        for (int j = 0; j < ranges_count; j++) {
            long long from = ranges[j].from;
            long long to = ranges[j].to;

            printf("checking: %lld <= %lld <= %lld", from, ing, to);

            if ((from <= ing) && (ing <= to)) {
                printf(" yes\n");
                fresh_count++;
                break;
            }
            printf("\n");

        }
    }

    printf("fresh count: %d\n", fresh_count);

}
