# Prompt A/B results

Generated: 2026-12-14T09:45:02Z

Models: deepseek-v4-flash, strix-v4  
Variants: crawler, v2-compact-exit, v3-keyword-procedure  
Target: http://127.0.0.1:8099/  
Repeats: 2

## Per cell

| model | variant | runs | crawl_first | keywords_mean | turns_mean | issues_mean | exits(0/2/3) |
|---|---|---|---|---|---|---|---|
| deepseek-v4-flash | crawler | 2 | 1.00 | 11.00 | 3.50 | 0.00 | 2/0/0 |
| deepseek-v4-flash | v2-compact-exit | 2 | 1.00 | 11.00 | 4.50 | 0.00 | 2/0/0 |
| deepseek-v4-flash | v3-keyword-procedure | 2 | 1.00 | 8.00 | 3.50 | 0.00 | 2/0/0 |
| strix-v4 | crawler | 2 | 1.00 | 6.00 | 5.00 | 0.00 | 1/0/0 |
| strix-v4 | v2-compact-exit | 2 | 1.00 | 11.50 | 3.00 | 0.00 | 2/0/0 |
| strix-v4 | v3-keyword-procedure | 2 | 1.00 | 4.00 | 2.00 | 0.00 | 1/0/0 |

## Variant verdict

| rank | variant | runs | crawl_first | keywords_mean | turns_mean | issues_mean | exits(0/2/3) |
|---|---|---|---|---|---|---|---|
| 1 | v2-compact-exit | 4 | 1.00 | 11.25 | 3.75 | 0.00 | 4/0/0 |
| 2 | crawler | 4 | 1.00 | 8.50 | 4.25 | 0.00 | 3/0/0 |
| 3 | v3-keyword-procedure | 4 | 1.00 | 6.00 | 2.75 | 0.00 | 3/0/0 |

**Recommendation: use v2-compact-exit (ranked first on crawl_first, keywords_mean, turns_mean).**
