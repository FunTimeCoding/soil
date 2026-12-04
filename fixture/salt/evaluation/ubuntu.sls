include:
  - extra

ubuntu_{{ grains['osrelease'] }}:
  pkg.installed:
    - name: charlie
