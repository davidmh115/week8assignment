# Overview

This project evaluates the use of Go for performing bootstrap sampling , a computer-intensive statistical method, as an alternative to R.

The goal is to:

1. Generate a dataset of ≥150 random observations.
2. Use bootstrap resampling to estimate the mean, standard error, and median.
3. Compare the performance and results between Go and R.

# Go Implementation

Random number generation uses the Mersenne Twister algorithm (seehuhn/mt19937) wrapped in Go’s rand.Rand. Bootstrap Procedure used 1000 resamples with replacement from 150 simulated observations and calculates mean, standard error, and median. 

## How to Run

bash 
cd go
go run .

## Testing and Benchmarks 

bash
cd go
go test ./internal/bootstrap
go test -bench=. ./internal/bootstrap

## Go Outputs

Bootstrap sample means (first 10): 
[50.21680068467129 51.55343333732554 50.48917317437585 51.13458222833618 51.33261601541651 50.969642415078745 50.44497671558565 50.51535001313712 50.91901965593651 51.90189688304977]
Bootstrap Mean: 50.7879
Bootstrap Standard Error: 0.8025
Bootstrap Median: 50.8016

We can see the means from the first 10 of 1000 resampled datasets. Each value is the mean of a bootstrap sample taken with replacement from the original 150 observations.

The Bootstrap Mean of 50.7879 is the average of all 1000 bootstrap sample means. It’s an estimate of the true mean of the dataset.

The Bootstrap Standard Error of 0.8025 measures the variability of the bootstrap sample means. A smaller value indicates that the mean estimate is more precise.

The Bootstrap Median of 50.8016 is the median of all 1000 bootstrap means. It gives a robust central value that is less sensitive to extreme resampled means.

Testing and benchmarking yielded the following: 

(cached)

ok  0.484s

The unit testing was passed and the program ran in very quick time. 

# R Implementation

Uses the boot package for bootstrap sampling. Generates 150 random normal observations (mean=50, sd=10). Performs 1000 bootstrap resamples and calculates mean, standard error, and median.

## How to Run 

Open bootstrap.R and Run: 

Rscript "path/to/bootstrap.R"

## R Outputs 

 [1,] 51.29902
 [2,] 50.30085
 [3,] 51.18142
 [4,] 49.64234
 [5,] 52.01011
 [6,] 50.84973
 [7,] 52.13950
 [8,] 51.33125
 [9,] 50.54580
[10,] 51.44792
Bootstrap Mean: 51.5681
Bootstrap Standard Error: 0.9035
Bootstrap Median: 51.5694

[Done] exited with code=0 in 1.044 seconds

We can see the means from the first 10 of the 1000 resampled datasets. Each value is calculated from a bootstrap sample taken with replacement from the original 150 observations.

The Bootstrap Mean of 51.5681 is the average of all 1000 bootstrap sample means. It estimates the true mean of the dataset.

The Bootstrap Standard Error of 0.9035 shows how much the bootstrap sample means vary. A larger value indicates more variability in the estimate of the mean.

The Bootstrap Median of 51.5694 is median of all 1000 bootstrap means, providing a robust measure of central tendency.

The code executed very fast at just over 1 second. 

# Comparison 

Both Go and R produced very similar estimates of the mean, standard error, and median using 1000 bootstrap resamples from the same-sized dataset (150 observations).The biggest difference came with the standard errors where Go gave us 0.8025 and R gave us 0.9035. However, this is most likely due to the random variation of different seeds. Go provided fast execution and even ran faster than R by a half second. While this doesn't seem like much it will be much more impactful with larger datasets. 

Between Go and Python, I found writing the Go code to be more difficult and required a lot more code to complete the same task. As we can see R was able to accomplish this task in just one file and less than 30 lines. I did like being able to create a separate stats go files for each of the mean, median, and standard deviation functions. This made the code easier to maintain. It was also possible to write unit tests and benchmarks to give a clearer view of performance. I did also like that Go had a faster execution speed. 

Overall, the results demonstrate that Go can reliably replicate standard statistical methods implemented in R, making it a viable alternative for computation-intensive tasks.

# GenAI Tools
ChatGPT was used for guidance in project structure and coding. Copilot in VScode was used to autofill some comments in the code. 