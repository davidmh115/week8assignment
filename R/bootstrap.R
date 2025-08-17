# Load required package
if(!require(boot)) install.packages("boot", repos='http://cran.us.r-project.org')
library(boot)

# Set seed for reproducibility 
set.seed(12345)

# Generate 150 random observations ~ N(50, 10)
n <- 150
data <- rnorm(n, mean = 50, sd = 10)

# Define a function to compute mean
mean_fun <- function(data, indices) {
  d <- data[indices]  # allows boot to resample
  return(mean(d))
}

# Bootstrap with 1000 resamples
boot_results <- boot(data, statistic = mean_fun, R = 1000)

# Print first few bootstrap means
print(head(boot_results$t, 10))

# Estimate bootstrap mean and standard error
boot_mean <- mean(boot_results$t)
boot_se <- sd(boot_results$t)
boot_median <- median(boot_results$t)

cat(sprintf("Bootstrap Mean: %.4f\n", boot_mean))
cat(sprintf("Bootstrap Standard Error: %.4f\n", boot_se))
cat(sprintf("Bootstrap Median: %.4f\n", boot_median))
