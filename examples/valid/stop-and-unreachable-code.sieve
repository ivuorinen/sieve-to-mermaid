require "fileinto";

if header :is "X-Loop" "me@example.com" {
    discard;
    stop;
}
fileinto "Processed";
stop;

# Nothing below runs: the diagram draws it without edges.
fileinto "Never";
if true {
    discard;
}
