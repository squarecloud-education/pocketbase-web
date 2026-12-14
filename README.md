# 🔗 Square Cloud PocketBase
## Host a PocketBase Backend on Square Cloud ☁️

> 🌐 Easily host your own PocketBase on Square Cloud: a database, user authentication, file storage, a realtime REST API and an admin dashboard in a single app.

---

## 🚀 How to host this project on Square Cloud

New to Square Cloud? Follow these steps in order. You will create an account, choose a plan and upload a ready-made zip: no coding needed.

> 💡 **Installing from the template catalog in the Square Cloud dashboard?** You type your admin email, and the dashboard generates the admin password and shows it once at the end of the installation: save it. The steps below are for uploading the `project.zip` yourself.

### 1️⃣ Create your Square Cloud account

Sign up on the [Square Cloud signup page](https://squarecloud.app/en/signup) with your email.

### 2️⃣ Choose a plan

Hosting on Square Cloud requires an active plan, and the upload in step 4 asks for one, so choose it now.

PocketBase runs in **256 MB of RAM**: the **[Hobby plan](https://squarecloud.app/en/pricing)** runs it, with room left for other apps. Your data lives in SQLite files inside the app, so you don't need a separate database. Compare every plan and its price on the [pricing page](https://squarecloud.app/en/pricing).

### 3️⃣ Download the project

Download **`project.zip`** from the [latest release](https://github.com/squarecloud-education/pocketbase-web/releases/latest). This is the file you upload in the next step: you don't need to extract it.

### 4️⃣ Upload it to Square Cloud

1. Open the [Square Cloud upload page](https://squarecloud.app/en/dashboard/new).
2. Select the **zip** option and send the `project.zip` you downloaded.
3. Select **Web Publication** and choose a subdomain, for example `my-pocketbase`. Your PocketBase will be at `https://my-pocketbase.squareweb.app`.
4. Open **Advanced configuration** and add the environment variables for your admin account:
   - `PB_ADMIN_EMAIL`: your email
   - `PB_ADMIN_PASSWORD`: a long password (10 characters or more)
5. Click **Deploy**.

![Uploading a project to Square Cloud](https://cdn.squarecloud.app/docs/articles/dashboard/uploading.gif)

### 5️⃣ Open the dashboard

Open `https://my-pocketbase.squareweb.app/_/` and log in with `PB_ADMIN_EMAIL` and `PB_ADMIN_PASSWORD`. From there you can create collections, set API rules and manage users.

The admin account is created only on the first start. On later starts the logs show `failed to create new superuser account: email: Value must be unique`, which is expected. Changing the variables afterwards doesn't change the password: change it in the dashboard instead.

Your API is at `https://my-pocketbase.squareweb.app/api/`. Read the [PocketBase documentation](https://pocketbase.io/docs/) to connect your frontend or app with the official JavaScript or Dart SDK.

---

## 🔄 Updating PocketBase

Your data is in the `pb_data` folder of the app, which is never part of `project.zip`, so an update keeps it. To update:

1. Back up `pb_data` from the dashboard (**Settings > Backups**) or download it from the app's files on Square Cloud.
2. Read the [PocketBase changelog](https://github.com/pocketbase/pocketbase/blob/master/CHANGELOG.md): versions before 1.0 can have breaking changes.
3. Replace the `pocketbase` file in the app with the Linux amd64 binary of the new version and restart the app.

---

## 📦 What's inside

- **PocketBase 0.40.6** (`pocketbase`), the official Linux amd64 binary, and its license (`LICENSE.md`).
- `main.go`, a small launcher that the Square Cloud Go runtime runs: it creates the admin account and starts PocketBase on port 80.
- `.squarecloud/.env`, the admin account variables.
- `squarecloud.app`, the Square Cloud configuration file.

The `pocketbase` binary is not stored in this repository: it ships inside the release `project.zip`. To build the project yourself, download `pocketbase_0.40.6_linux_amd64.zip` from the [PocketBase 0.40.6 release](https://github.com/pocketbase/pocketbase/releases/tag/v0.40.6) and put the `pocketbase` file next to `main.go`.

---

## 📚 About the project

The goal of this project is to let you host a PocketBase instance on Square Cloud, so you get a complete backend for your web and mobile apps without managing servers. PocketBase is open source under the [MIT license](https://github.com/pocketbase/pocketbase/blob/master/LICENSE.md).

---

🙋‍♂️ **Questions or suggestions?** Contact [Square Cloud Support](https://squarecloud.app/sac) or open an issue in this repository!

---

## 🙏 Credits

Maintained by [@JoaoOtavioS](https://github.com/JoaoOtavioS) on GitHub.
