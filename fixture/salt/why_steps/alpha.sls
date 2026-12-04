include:
{% if grains['os'] == 'Solaris' %}
  - beta
  - gamma
{% endif %}
{% if grains['os'] == 'Debian' %}
  - beta
{% endif %}
  - epsilon

alpha_package:
  pkg.installed:
    - name: alpha
