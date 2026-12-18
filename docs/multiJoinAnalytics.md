# Pipeline: multiJoinAnalytics

```mermaid
flowchart LR
  subgraph ext[" "]
    style ext fill:#f5f5f5,stroke:#bbb,stroke-dasharray:4
    s6(["Analytics Shipments
AnalyticsEvent"])
    s7["Split Analytics Orders"]
    s8["Split Analytics Payments"]
  end
  s24>"High Value Analytics
AnalyticsResult"]
  s25{{"Key Orders For Multi Join
AnalyticsEvent"}}
  s26{{"Key Payments For Multi Join
AnalyticsEvent"}}
  s27{{"Key Shipments For Multi Join
AnalyticsEvent"}}
  s28["Multi Join Analytics Events
AnalyticsResult"]
  s29{"Route Analytics Result"}
  s30>"Standard Analytics
AnalyticsResult"]
  s31[\"Write High Value Analytics
AnalyticsResult"/]
  s32[\"Write Standard Analytics
AnalyticsResult"/]
  s29 --> s24
  s7 -.-> s25
  s8 -.-> s26
  s6 -.-> s27
  s25 --> s28
  s26 --> s28
  s27 --> s28
  s28 --> s29
  s29 --> s30
  s24 --> s31
  s30 --> s32
```
