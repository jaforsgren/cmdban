package seen

import "github.com/jaforsgren/cmdban/internal/fsutil"

// writeFile is the app's atomic, symlink-safe writer; it lives apart from seen.go, which every app
// keeps byte-identical, because the import path names the app's module.
var writeFile = fsutil.WriteFileAtomic
