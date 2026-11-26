# Length-prefixed TCP framing
- First two byte will tell the length of the payload -> 2 Bytes = 16 Bits -> Payload of 2^17-1 length possible
- Using TCP based communication instead of HTTP or GRPC to avoid the overhead or headers that are not usefull for our application
- Using big endian notation which is preffered for Network communications
    -  Placing the most significant byte first allows network switches and routers to make forwarding decisions before the entire packet is received, reducing latency.
    - Network protocols rely heavily on inequality checks (e.g., determining if an address is within a specific range). Big-endian allows these comparisons to begin with the most significant byte immediately.
