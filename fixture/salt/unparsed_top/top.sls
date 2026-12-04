base:
  '*':
{% with role = 'alpha' %}
    - {{ role }}
{% endwith %}
