# Lima Desktop: new machine and SSH identity for a cloned instance, only once.
# Lima joins every boot script into one, so this one runs in a subshell and never exits it.
(
  set -eu
  marker=/var/lib/lima-desktop/identity-@TOKEN@
  if [ ! -e "$marker" ]; then
    if [ -f /etc/machine-id ]; then
      tr -d - </proc/sys/kernel/random/uuid >/etc/machine-id
      if [ -f /var/lib/dbus/machine-id ] && [ ! -L /var/lib/dbus/machine-id ]; then
        cp /etc/machine-id /var/lib/dbus/machine-id
      fi
    fi
    rm -f /etc/ssh/ssh_host_*_key /etc/ssh/ssh_host_*_key.pub
    ssh-keygen -A
    if command -v restorecon >/dev/null 2>&1; then restorecon -R /etc/ssh /etc/machine-id; fi
    rm -f /var/lib/systemd/random-seed
    mkdir -p "${marker%/*}"
    : >"$marker"
  fi
)
