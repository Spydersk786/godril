# Handling concurrent clients and multiple messages from each
- For loop in server to handle multiple messages and catching io.EOF error in case the client is done
- Closing the connection from client side was missed
- Added Echo back to client using conn.Write.
- Used go routines, wait group to simulatate multiple concurrent clients.
- In case a payload length >= 65536 is made by client, Overflow occurs while parsing the length to 16 bit integer at client side, Hence server recieves the wrong payload length and desync happens.