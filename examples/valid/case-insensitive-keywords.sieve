# Sieve identifiers are case-insensitive.
REQUIRE "fileinto";

IF Header :Contains "Subject" "Hello" {
    FileInto "Greetings";
} ELSIF Size :Over 1M {
    Keep;
} Else {
    Discard;
}
