- Chunk - 1024 bytes
- Block - 64 bytes (512 bits)
- Word -  16 bytes (32 bits)
- Each block is parsed in little-endian order into message words m0 ... m15 and compressed.
- The input chaining value h0 ... h7 for the first block of each chunk is composed of the key words k0 ... k7. In the hash mode, k0 ... k7 are the constants IV0 ... IV7, and no additional flags are set. The input chaining value for subsequent blocks in each chunk is the output of
the truncated compression function for the previous block.
- The first block of each chunk sets the CHUNK_START flag (cf. Table 3), and the last block of each chunk sets the CHUNK_END flag. If a chunk contains only one block, that block sets both CHUNK_START and CHUNK_END. If a chunk is the root of its tree, the last block of that chunk also sets the ROOT flag.
- he block length b is the number of input bytes in each block, i.e., 64 for all blocks except the last block of the last chunk, which may be short.
- The counter t for each block is the chunk index, i.e., 0 for all blocks in the first chunk, 1 for all blocks in the second chunk, and so on.


- T1: hash any input of 64 bytes or fewer, Print the 32-byte digest as 64 lowercase hex characters.
  1. take a input "abcd"
  2. define IV constants
  3.



The corrected version
Take the inputs: h, m, t, b, d.
Build the 16-word state v0..v15 (a 4×4 matrix):
v0..v7   = h0..h7
v8..v11  = IV0..IV3
v12, v13 = t0, t1
v14, v15 = b, d

The message m is not in the matrix. It is fed in during the rounds.

Run 7 rounds. Each round does the following:
8 G calls: 4 on the columns, then 4 on the diagonals.
Each G call uses 4 state words plus 2 message words (mx, my), and does 8 steps: 4 additions and 4 XOR-rotates (by 16, 12, 8 and 7).
After the round (except the 7th), permute the message words with the table P.
Finalize: out[i] = v[i] ^ v[i+8] for i = 0..7, and out[i+8] = v[i+8] ^ h[i].
Return the output:
If this is the ROOT compression, as in both of our cases, the hash is out[0..7] as little-endian bytes (32 bytes).
If it isn't root, out[0..7] becomes the next h (the next block, or the parent node).
