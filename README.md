# Implement ccb3sum a clone of b3sum

- [x] Step 0: Read the BLAKE3 paper and setup the repo
- [x] Step 1: Implement the compress function to hash input <= 64 bytes
- [x] Step 2: Extend the compress function to hash input <= 1024 bytes (1 full chunk)
- [ ] Step 3: Extend the code to hash input of any length bu spilting them into chunks and combining into a tree ⭐️
- [ ] Step 4: Support extended output with the -l / --length flag.
- [ ] Step 5: Turn code into a proper command line tool that reads files.
- [ ] Step 6: Handle errors and large files properly.
- [ ] Step 7: Add keyed hashing with the --keyed flag.
- [ ] Step 8: Add key derivation with the --derive-key flag.
- [ ] Step 9: Verify your whole implementation against the official test vectors.
