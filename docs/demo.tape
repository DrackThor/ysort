# Render from the repository root: vhs docs/demo.tape
Output docs/demo.gif

Set Shell "bash"
Set FontSize 15
Set Width 1200
Set Height 900
Set Padding 20
Set TypingSpeed 40ms
Set Theme "Catppuccin Mocha"

# Work on copies of the test-case fixtures.
Hide
Type "export BAT_PAGING=never"
Enter
Type "mkdir -p /tmp/ysort-demo/"
Enter
Type "cp test-cases/inputs/*.yaml /tmp/ysort-demo/"
Enter
Type "cp .ysort.example.yaml /tmp/ysort-demo/.ysort.yaml"
Enter
Type "cd /tmp/ysort-demo && clear"
Enter
Sleep 3s
Show

Type "# Sort in place (-i)"
Enter
Type "bat k8s-namespace.yaml"
Enter
Sleep 4s
Type "clear"
Enter
Sleep 1s
Type "ysort -k -i k8s-namespace.yaml && bat k8s-namespace.yaml"
Enter
Sleep 4s
Type "clear"
Enter

Type "# Recursive alphabetical sort, comments stay attached"
Enter
Type "bat docker-compose.yaml"
Enter
Sleep 4s
Type "clear"
Enter
Sleep 1s
Type "ysort docker-compose.yaml > docker-compose-sorted.yaml && bat docker-compose-sorted.yaml"
Enter
Sleep 4s
Type "clear"
Enter

Type "# Kubernetes root key order (-k)"
Enter
Type "bat k8s-service.yaml"
Enter
Sleep 4s
Type "clear"
Enter
Sleep 1s
Type "ysort -k k8s-service.yaml > k8s-service-sorted.yaml && bat k8s-service-sorted.yaml"
Enter
Sleep 4s
Type "clear"
Enter

Type "# Multi-document files: every document sorted, order kept"
Enter
Type "bat k8s-multi-document.yaml"
Enter
Sleep 4s
Type "clear"
Enter
Sleep 1s
Type "ysort -k k8s-multi-document.yaml > k8s-multi-document-sorted.yaml && bat k8s-multi-document-sorted.yaml"
Enter
Sleep 4s
Type "clear"
Enter

Type "# Sort lists of objects by key with a config file (-c)"
Enter
Type "bat .ysort.yaml"
Enter
Sleep 4s
Type "clear"
Enter
Sleep 1s
Type "grep 'consul-egress' neuvector-runtime-group.yaml"
Enter
Sleep 2s
Type "ysort -k -c .ysort.yaml neuvector-runtime-group.yaml > neuvector-runtime-group-sorted.yaml"
Enter
Type "bat -r 12:40 -H 17 -H 34 neuvector-runtime-group-sorted.yaml"
Enter
Sleep 4s
Type "clear"
Enter

Type "# Write to a new file (-o)"
Enter
Type "ysort -k -o k8s-pvc-sorted.yaml k8s-pvc.yaml && bat k8s-pvc-sorted.yaml"
Enter
Sleep 4s
Type "clear"
Enter

Type "ysort --version"
Enter
Sleep 3s

Hide
Type "cd - && rm -rf /tmp/ysort-demo"
Enter
