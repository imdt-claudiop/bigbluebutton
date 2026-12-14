#!/bin/bash
# Converts documents through the running service the way bbb-web calls convert-local.sh:
#   convert-service.sh <input> <output.pdf> pdf <timeout> [<notes dir>]
# from a container that has only the socket volume, as the web container will have.
#
# Usage: test/run-conversions.sh <socket volume> <directory with documents> <output directory>
# WEB_IMAGE: any image with bash, curl and tar (default: the local BigBlueButton development image).
set -u
volume="$1"
inputs="$(realpath "$2")"
outputs="$(realpath "$3")"
here="$(dirname "$(realpath "$0")")"
image="${WEB_IMAGE:-imdt/bigbluebutton:4.1.x-develop}"
mkdir -p "$outputs"
chmod 777 "$outputs"

docker run --rm --user 998 --network none --entrypoint bash \
	-v "$volume":/run/office-conversion \
	-v "$inputs":/in:ro -v "$outputs":/out \
	-v "$here/../client/convert-service.sh":/convert-service.sh:ro \
	"$image" -c '
status=0
check() { # name, notes dir or empty
	local pdf=/out/$1.pdf
	if [ -s "$pdf" ] && [ "$(head -c 5 "$pdf")" = "%PDF-" ]; then echo "  pdf ok: $(stat -c %s "$pdf") bytes"; else echo "  NO PDF"; status=1; fi
	if [ -n "$2" ]; then echo "  notes: $(ls "$2" 2>/dev/null | tr "\n" " ")"; fi
}
run() { # file, timeout, with notes (0/1)
	local name=${1%.*}${3/1/-notes}; name=${name%0}
	local notes=""
	[ "$3" = 1 ] && notes=/out/$name-speakernotes
	rm -rf "$notes"
	local t0=$(date +%s.%N)
	/convert-service.sh "/in/$1" "/out/$name.pdf" pdf "$2" $notes
	local rc=$?
	printf "%s (notes=%s): rc=%s in %.2fs\n" "$1" "$3" "$rc" "$(echo "$(date +%s.%N) - $t0" | bc)"
	[ $rc -eq 0 ] || status=1
	check "$name" "$notes"
}
for f in /in/*; do
	f=$(basename "$f")
	run "$f" 60 0
	case "$f" in *.pptx|*.odp) run "$f" 60 1 ;; esac
done
exit $status
'
