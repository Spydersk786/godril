# Ring buffer using channels, then the same with mutex + slice
- Channels are thread safe hence we didn't need any explicit lock which made them faster then mutex and slice when benchmarked
- Though Mutex + slice offer more control over the buffer than channels 