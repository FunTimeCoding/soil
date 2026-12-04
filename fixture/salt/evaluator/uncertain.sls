{% if grains['virtual'] == 'kvm' %}
november_{{ pillar['stage'] }}:
  pkg.installed:
    - name: november
{% endif %}

oscar_always:
  pkg.installed:
    - name: oscar
