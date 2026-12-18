# Lists a Makefile's commands: "name: ... ## what it does", under "##@ Group" headings. A name is listed once.
BEGIN { FS = ":.*## " }
/^##@ / { group = substr($0, 5); next }
/^[a-z-]+:.*## / && !seen[$1]++ { if (group != "") { printf "\n%s\n", group; group = "" } printf "  make %-19s %s\n", $1, $2 }
