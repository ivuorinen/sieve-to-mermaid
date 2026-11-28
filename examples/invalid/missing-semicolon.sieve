require "fileinto";

# The fileinto command is not terminated before the closing brace.
if header :contains "Subject" "test" {
    fileinto "Test"
}
