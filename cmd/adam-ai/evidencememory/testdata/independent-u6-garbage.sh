#!/bin/sh
if [ "$1" = export ]; then printf "{\"version\":\"0.2.0\",\"observations\":[{\"project\":\"x\"}],\"prompts\":[]}" > "$2"; fi
exit 0
