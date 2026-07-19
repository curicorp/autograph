# opt out of this safe directory check; we're only using this for bind mounting git folders to test autograph itself in ci
git config --global --add safe.directory '*' && ./ezbuild
