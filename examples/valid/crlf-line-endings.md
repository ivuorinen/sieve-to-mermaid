# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/crlf-line-endings.sieve"])
  d0[("Reports")]
  s0 -->|"fileinto"| d0
  d1>"vacation reply"]
  s0 -->|"vacation"| d1
  d2[("INBOX")]
  s0 -->|"implicit keep"| d2
```

## examples/valid/crlf\-line\-endings\.sieve

- Requires: fileinto, vacation
- Destinations: fileinto Reports, vacation, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/crlf-line-endings.sieve"])
  n1{"header :contains #quot;Subject#quot; #quot;report#quot;"}
  n0 --> n1
  n2["fileinto #quot;Reports#quot;"]
  n1 -->|"yes"| n2
  n3["vacation :days 1 #quot;Thanks, I got your message. .And this li…#quot;"]
  n1 -->|"no"| n3
  n4(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n2 --> n4
  n3 --> n4
```
