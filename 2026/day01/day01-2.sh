sort input |uniq -c |sort -n |tail -3 |awk '{print $2}' |paste -d** - - - |bc -qi
