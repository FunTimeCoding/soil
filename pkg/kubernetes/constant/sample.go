package constant

const FixtureHost = "https://kubernetes.test"
const FixtureConfiguration = `apiVersion: v1
kind: Config
clusters:
- name: alfa
  cluster:
    server: https://127.0.0.1:1
- name: bravo
  cluster:
    server: https://127.0.0.1:1
contexts:
- name: alfa
  context:
    cluster: alfa
    user: charlie
- name: bravo
  context:
    cluster: bravo
    user: charlie
users:
- name: charlie
  user:
    token: delta
current-context: %s
`
