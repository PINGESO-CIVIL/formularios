# Seguridad e higiene Git del Hito 2

Evidencia para los criterios 1 y 5 de la entrega. El pipeline corresponde al tag
[`hito-2`](https://github.com/PINGESO-CIVIL/formularios/releases/tag/hito-2) y al commit
`f22f267bd495471d8805bc41fd44d8bce47cf49d`. Los jobs `seguridad` e `imagen`
terminaron en verde. [Run de GitHub Actions](https://github.com/PINGESO-CIVIL/formularios/actions/runs/46794414052).

## Escaneos de CI

| Verificación          | Resultado                                         | Job                                                                                                 |
| --------------------- | ------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
| `trivy fs .`          | 0 vulnerabilidades HIGH o CRITICAL con corrección | [seguridad](https://github.com/PINGESO-CIVIL/formularios/actions/runs/46794414052/job/143164815954) |
| `trivy image api:ci`  | 0 vulnerabilidades HIGH o CRITICAL con corrección | [imagen](https://github.com/PINGESO-CIVIL/formularios/actions/runs/46794414052/job/143165831155)    |
| `trivy image web:ci`  | 0 vulnerabilidades HIGH o CRITICAL con corrección | [imagen](https://github.com/PINGESO-CIVIL/formularios/actions/runs/46794414052/job/143165831155)    |
| Gitleaks en historial | 0 hallazgos                                       | [seguridad](https://github.com/PINGESO-CIVIL/formularios/actions/runs/46794414052/job/143164815954) |

Trivy corrió con `severity: HIGH,CRITICAL` e `ignore-unfixed: true`.

![Extractos de CI con los tres comandos de Trivy y el resultado de Gitleaks](seguridad-ci-hito-2.png)

## Bloqueo local del commit

El 17 de diciembre de 2026 instalamos Lefthook en una copia aislada del tag
`hito-2` y preparamos un archivo con valores ficticios. Durante el intento de
commit, el hook `pre-commit` ejecutó `gitleaks protect --staged --redact`,
detectó dos coincidencias y devolvió código 1. `HEAD` siguió en `f22f267`.

![Lefthook y Gitleaks bloquean el commit con valores ficticios](lefthook-gitleaks-hito-2.png)

## Protección de main y remotos

El 17 de diciembre de 2026 verificamos en GitHub que `main` exige un PR con al
menos una aprobación y los checks `calidad`, `seguridad` e `imagen`. La regla
impide los pushes forzados y la eliminación de la rama.

`origin` apunta a `https://github.com/PINGESO-CIVIL/formularios.git` para
`fetch` y `push`. Los worktrees locales comparten esta configuración.

[Evidencia de SonarQube](sonarqube-hito-2.md) ·
[Issue de entrega #31](https://github.com/PINGESO-CIVIL/formularios/issues/31).
