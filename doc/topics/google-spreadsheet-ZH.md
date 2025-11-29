# Google 电子表格集成

## 设置

运行 gcloud init 以设置新配置文件：

```shell
gcloud init
```

启用 Sheet API：

```shell
gcloud services enable sheets.googleapis.com
```

您需要为您的 bbgo 应用程序设置服务账户， 
查看以下文档以设置身份验证：

<https://developers.google.com/identity/protocols/oauth2/service-account>

和 

<https://developers.google.com/workspace/guides/create-credentials>

下载 JSON 令牌文件并将其存储在安全的地方。

### 设置服务账户权限

转到 Google Workspace 并添加"管理全域委派"，添加您的客户端并使用以下范围：

```
https://www.googleapis.com/auth/drive
https://www.googleapis.com/auth/drive.file
https://www.googleapis.com/auth/drive.readonly
https://www.googleapis.com/auth/spreadsheets
https://www.googleapis.com/auth/spreadsheets.readonly
```


### 在您的 bbgo.yaml 中添加设置

```shell
services:
  googleSpreadSheet:
    jsonTokenFile: ".credentials/google-cloud/service-account-json-token.json"
    spreadSheetId: "YOUR_SPREADSHEET_ID"
```

