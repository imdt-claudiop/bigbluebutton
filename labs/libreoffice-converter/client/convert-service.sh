#!/bin/bash
set -e
set -u
PATH="/bin/:/usr/bin/"
# Seconds since the script started; bbb-web kills it when the timeout (param 4) runs out
SECONDS=0

# Conversion of an office file to PDF by the conversion service, over its Unix socket. Meant for the
# bbb-web container, in place of convert-cool.sh, and called as bbb-web calls convert-local.sh.

# This script receives up to five params
# Param 1: Input office file path (e.g. "/tmp/test.odt")
# Param 2: Output pdf file path (e.g. "/tmp/test.pdf")
# Param 3: Output format (pdf default; the service makes only PDF)
# Param 4: Timeout (secs) (optional)
# Param 5: Speaker notes output directory (optional). The same run that makes the PDF saves the notes of
#          every visible slide as <dir>/slide-N.txt; notes that take too long are dropped, and the PDF is
#          still delivered

SOCKET="${CONVERSION_SOCKET:-/run/office-conversion/conversion.sock}"

if (( $# == 0 )); then
	echo "Missing parameter 1 (Input office file path)"
	exit 1
elif (( $# == 1 )); then
	echo "Missing parameter 2 (Output pdf file path)"
	exit 1
fi

source="$1"
dest="$2"
convertTo="${3:-pdf}"
timeoutSecs="${4:-60}"
speakerNotesDest="${5:-}"

if [ "$convertTo" != "pdf" ]; then
	echo "Only conversion to pdf is supported"
	exit 1
fi

# The run gets the whole time the caller still has, keeping 2 s to copy the PDF and the notes. Only
# reading the notes is time-boxed: it stops at half of the timeout and the PDF is kept
budget=$(( 10#$timeoutSecs - SECONDS - 2 ))
if (( budget < 1 )); then
	echo "Not enough time left for the conversion"
	exit 1
fi

headers=(-H "Conversion-Timeout: $budget")
if [ -n "$speakerNotesDest" ]; then
	headers+=(-H "Notes-Deadline: $(( 10#$timeoutSecs / 2 > 0 ? 10#$timeoutSecs / 2 : 1 ))")
fi

workDir="$(mktemp -d)"
# The PDF becomes the output file only when the conversion succeeded
tmp="${dest}.part"
trap 'rm -rf "$workDir" "$tmp"' EXIT

curl -fsS --max-time "$budget" --unix-socket "$SOCKET" "${headers[@]}" \
	--data-binary "@$source" -o "$workDir/result.tar" http://conversion/
tar --extract --file "$workDir/result.tar" --directory "$workDir" --no-same-owner --no-same-permissions
[ -s "$workDir/file.pdf" ]
cp "$workDir/file.pdf" "$tmp"
mv "$tmp" "$dest"

# Notes are copied only when every slide was saved; a failure here keeps the PDF
if [ -n "$speakerNotesDest" ] && [ -f "$workDir/speakernotes/.complete" ]; then
	rm -f "$workDir/speakernotes/.complete"
	rm -rf "$speakerNotesDest"
	mkdir -p "$speakerNotesDest" && cp -r "$workDir/speakernotes/." "$speakerNotesDest/" || rm -rf "$speakerNotesDest"
fi
exit 0
