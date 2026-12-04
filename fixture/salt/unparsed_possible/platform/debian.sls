{% with name = 'debian' %}
{{ name }}_package:
  pkg.installed
{% endwith %}
