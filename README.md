# l3-argocd-env

Env repository for SFOS's Argo CD canary demo (SDLCAgent roadmap 6). Argo CD
on the SFOS dev cluster deploys `apps/sfos-sample/overlays/production` into
namespace `sfos-dev` as an Argo Rollouts canary: 50 %, a pause SFOS resumes,
then 100 %. SFOS releases by opening and merging pull requests that pin the
image digest in the overlay. Manifests only; nothing secret belongs here.

The Argo CD project allows only a `Rollout` and a `Service`, only in
`sfos-dev`.
