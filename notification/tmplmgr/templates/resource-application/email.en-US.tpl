{{/* title section */}}
Resource request{{if .is_staging}} [staging]{{end}}
---
{{/* content section */}}
<html>
    <body>
        <h3>Resource request</h3>
        <p>User {{.user_name}} (UUID: {{.user_uuid}}) has requested the resource {{.resource_sku}}. Please process the request soon.</p>
        {{if .portal_url}}
        <p>Portal: <a href="{{.portal_url}}">{{.portal_url}}</a></p>
        {{end}}
    </body>
</html>
