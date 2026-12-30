{{/* title section */}}
Top-up successful
---
{{/* content section */}}
<html>
    <body>
        <h3>Account top-up successful</h3>
        <p>Account: {{.user_name}}</p>
        <p>Order number: {{.order_number}}</p>
        <p>Amount: ${{.amount}}</p>
        <p><a href="{{.recharge_detail_url}}">Order details</a></p>
    </body>
</html>
