# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/case-insensitive-keywords.sieve"])
  d0[("Greetings")]
  s0 -->|"fileinto"| d0
  d1[("INBOX")]
  s0 -->|"keep"| d1
  d2(["discard"])
  s0 -->|"discard"| d2
```

## examples/valid/case\-insensitive\-keywords\.sieve

- Requires: fileinto
- Destinations: fileinto Greetings, keep INBOX, discard

```mermaid
flowchart TD
  n0(["examples/valid/case-insensitive-keywords.sieve"])
  n1{"Header :Contains #quot;Subject#quot; #quot;Hello#quot;"}
  n0 --> n1
  n2["FileInto #quot;Greetings#quot;"]
  n1 -->|"yes"| n2
  n3{"Size :Over 1M"}
  n1 -->|"no"| n3
  n4["Keep"]
  n3 -->|"yes"| n4
  n5["Discard"]
  n3 -->|"no"| n5
  n6(["end"])
  n2 --> n6
  n4 --> n6
  n5 --> n6
```
