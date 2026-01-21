# JWT Token and Microsoft Graph API

Template to connect to GOV Notify API to send SMS and Emails using the GOV Notify API. Also ability to download files from SharePoint.

JWT Header:
{
"alg":"H256",
"typ": "JWT"
}

Converted to Base64 URL

{
"iss": "code",
"iat": Unix Epoch Time
}

The above two into Base64 Url combined with full stop and then secret added using HMACSHA256
