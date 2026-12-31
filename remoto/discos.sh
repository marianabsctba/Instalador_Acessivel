# nome|tamanho em bytes|modelo|serie|1 se for a midia do instalador
r=$(mount -p | awk '$2=="/"{print $1}'); r=${r#/dev/}
p=$(glabel status -s | awk -v r="$r" '$1==r{print $3}'); live=$(echo "${p:-$r}" | sed -E 's/(p|s)[0-9]+[a-h]?$//')
for d in $(sysctl -n kern.disks); do
	geom disk list $d | awk -v d=$d -v live="$live" '
	/^ *Mediasize:/{s=$2} /^ *descr:/{sub(/^ *descr: */,"");m=$0} /^ *ident:/{sub(/^ *ident: */,"");i=$0}
	END{print d "|" s "|" m "|" i "|" (d==live)}'
done
