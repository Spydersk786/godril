# Rebuild the broker's offset index
- Recovery happens in case the server is restarted by reading the file sizes in the directory.
- In case of presence of partial writes recovery can be done by truncating the file to valid message leading to some data loss.
