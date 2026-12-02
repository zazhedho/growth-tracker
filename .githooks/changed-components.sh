classify_changes() {
    files=$(git diff --name-only --no-renames "$@" -- \
        compose.yaml .github/workflows/ .githooks/) || return 1
    if [ -n "$files" ]; then
        backend=true
        frontend=true
        return 0
    fi

    files=$(git diff --name-only --no-renames "$@" -- \
        ':(glob)**/*.go' go.mod go.sum migrations/ Dockerfile .dockerignore \
        Makefile .golangci.yml internal/ cmd/ docs/postman/) || return 1
    if [ -n "$files" ]; then
        backend=true
    fi

    files=$(git diff --name-only --no-renames "$@" -- frontend/) || return 1
    if [ -n "$files" ]; then
        frontend=true
    fi
}
