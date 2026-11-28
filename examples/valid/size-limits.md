# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/size-limits.sieve"])
  d0(["reject"])
  s0 -->|"reject"| d0
  d1[("Large")]
  s0 -->|"fileinto"| d1
  d2[("Tiny")]
  s0 -->|"fileinto"| d2
  d3[("INBOX")]
  s0 -->|"implicit keep"| d3
```

## examples/valid/size\-limits\.sieve

- Requires: reject, fileinto
- Destinations: reject, fileinto Large, fileinto Tiny, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/size-limits.sieve"])
  n1{"size :over 25M"}
  n0 --> n1
  n2["reject #quot;This message is larger than 25 MB and wa…#quot;"]
  n1 -->|"yes"| n2
  n3["stop"]
  n2 --> n3
  n4{"size :over 5M"}
  n1 -->|"no"| n4
  n5["fileinto #quot;Large#quot;"]
  n4 -->|"yes"| n5
  n6{"size :under 2K"}
  n4 -->|"no"| n6
  n7["fileinto #quot;Tiny#quot;"]
  n6 -->|"yes"| n7
  n8(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n3 --> n8
  n5 --> n8
  n7 --> n8
  n6 -->|"no"| n8
```
