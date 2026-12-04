{% if grains['virtual'] == 'kvm' %}
kilo_{{ grains['osrelease'] }}:
  pkg.installed:
    - name: kilo
{% endif %}
{% if grains['osrelease'] | float >= 12 %}
lima_recent:
  pkg.installed:
    - name: lima
{% endif %}

mike_always:
  pkg.installed:
    - name: mike
