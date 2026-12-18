# Pipeline: invokeSubstreamAnalytics

```mermaid
flowchart LR
  s17["Invoke Analytics Substream
AnalyticsResult"]
  s18(["Substream Analytics Input
AnalyticsEvent"])
  s19[\"Write Substream Analytics
AnalyticsResult"/]
  s18 --> s17
  s17 --> s19
```
