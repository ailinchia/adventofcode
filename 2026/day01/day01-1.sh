sort input |uniq -c |sort -n |head -3 |awk '{print $2}' |paste -d** - - - |bc -qi
