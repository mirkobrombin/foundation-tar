# tar

Tar archives for Foundation programs that must read and write the same bytes as Go's
`archive/tar`. It is meant for archives shared with Go programs, where one side writes and the
other reads, or where a digest covers the archive.

- `Encode` writes the header blocks of an entry as `Writer.WriteHeader` does when no format is
  asked for: the time rounded to the second, USTAR when the header fits, PAX records for long or
  non-ASCII names and numbers USTAR cannot hold, GNU when only GNU can.
- `NewWriter` keeps track of an archive being written: `Next` gives the padding of the entry
  before and the header of the next, `Accept` counts the content written, `Close` gives the end.
  It refuses content beyond an entry's size and an entry left short, as Go does.
- `NewReader` reads an archive from a `Source` entry by entry: `Next` gives the next `Header`,
  or `None` at the end, and `Read` its content. USTAR, PAX (local and global), GNU long names
  and links, old V7 headers, base-256 numbers and archives that end without their zero blocks
  are read as Go reads them, and the same archives fail with the same errors.
- `Describe` words an `Error` as Go words it.

GNU sparse files are not expanded.

## Use

```
dependency tar ^0.1.0 registry foundation
```

```foundation
import std.bytes
import std.text
import tar

fn archived(name String, content bytes.Bytes) Result<own bytes.Bytes, tar.Error> {
    const size = content.Len() else {
        return .Err(.TooLong)
    }
    const wide = i64.From(size) else {
        return .Err(.TooLong)
    }
    var writer = tar.NewWriter()
    var header = tar.Empty()
    header.Name = text.Copy(name)
    header.Mode = 420
    header.Size = wide
    const head = writer.Next(header) else error {
        return .Err(error)
    }
    writer.Accept(size) else error {
        return .Err(error)
    }
    const end = writer.Close() else error {
        return .Err(error)
    }
    const builder = bytes.NewBuilder(size + 8192) else {
        return .Err(.TooLong)
    }
    var out = builder
    out.Write(head) else {
        return .Err(.TooLong)
    }
    out.Write(content) else {
        return .Err(.TooLong)
    }
    out.Write(end) else {
        return .Err(.TooLong)
    }
    const done = out.Finish() else {
        return .Err(.TooLong)
    }
    .Ok(done)
}
```

## Tests

```sh
foundationc package resolve .
foundationc test .
```

`testdata/go.txt` holds headers encoded by Go and archives decoded by Go; `gen` writes it again.

## License

MIT OR Apache-2.0.
