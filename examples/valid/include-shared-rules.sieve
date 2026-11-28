require ["include"];

# Shared rules run first; they may end processing with "stop".
include :global "spam-rules";
include :personal "lists";

if header :is "X-Priority" "1" {
    keep;
    stop;
}
