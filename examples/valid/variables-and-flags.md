# Sieve rules

Scripts: 1

## Overview

```mermaid
flowchart LR
  s0(["examples/valid/variables-and-flags.sieve"])
  d0[("Projects/${tag}")]
  s0 -->|"fileinto"| d0
  d1[("INBOX")]
  s0 -->|"implicit keep"| d1
```

## examples/valid/variables\-and\-flags\.sieve

- Requires: variables, imap4flags, fileinto
- Destinations: fileinto Projects/\$\{tag\}, implicit keep INBOX

```mermaid
flowchart TD
  n0(["examples/valid/variables-and-flags.sieve"])
  n1{"header :matches #quot;Subject#quot; #quot;[*] *#quot;"}
  n0 --> n1
  n2["set :lower #quot;tag#quot; #quot;${1}#quot;"]
  n1 -->|"yes"| n2
  n3{"string :is #quot;${tag}#quot; [#quot;bug#quot;, #quot;feature#quot;]"}
  n2 --> n3
  n4["setflag #quot;$Tracked#quot;"]
  n3 -->|"yes"| n4
  n5["fileinto #quot;Projects/${tag}#quot;"]
  n4 --> n5
  n6{"hasflag :contains #quot;$Tracked#quot;"}
  n5 --> n6
  n3 -->|"no"| n6
  n1 -->|"no"| n6
  n7["removeflag #quot;\Seen#quot;"]
  n6 -->|"yes"| n7
  n8(["end: implicit keep → INBOX unless keep, fileinto, redirect, pipe, discard or reject ran"])
  n7 --> n8
  n6 -->|"no"| n8
```
