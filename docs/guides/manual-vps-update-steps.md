ম্যানুয়াল আপডেট প্রসেস খুবই সহজ। প্রতিবার কোড আপডেট করতে এই ধাপগুলো ফলো করবেন:

---

**আপনার PC তে (VS Code / Terminal):**

**Step 1 — কোড push করুন GitHub-এ:**

```
git add .
git commit -m "your changes"
git push origin main
```

---

**VPS-এ SSH করে (PowerShell দিয়ে):**

**Step 2 — SSH login:**

```
ssh root@187.124.209.138
```

**Step 3 — Latest code pull করুন:**

```
cd /opt/kazi && git pull
```

**Step 4 — Docker image rebuild ও restart:**

```
docker compose build backend worker frontend
```

```
docker compose up -d backend worker frontend
```

**Step 5 — নতুন migration থাকলে চালান:**

```
docker run --rm -v /opt/kazi/backend/migrations:/migrations --network kazi_kazi_net migrate/migrate -path=/migrations -database "postgres://postgres:kazidb2026@postgres:5432/kazi_db?sslmode=disable" up
```

**Step 6 — চেক করুন:**

```
docker compose ps
```

---

**মোটকথা, প্রতি আপডেটে VPS-এ মাত্র ৩টা কমান্ড:**

```
cd /opt/kazi && git pull
docker compose build backend worker frontend
docker compose up -d backend worker frontend
```

নতুন migration না থাকলে Step 5 লাগবে না।

⚠️ **একটা সমস্যা:** আগের GitHub PAT expire হয়ে গেছে, তাই `git pull` কাজ করবে না। আগে নতুন PAT বানাতে হবে:

1. GitHub → Settings → Developer settings → Personal access tokens → Generate new token
2. `repo` permission দিন
3. VPS-এ remote URL আপডেট করুন:

```
cd /opt/kazi && git remote set-url origin https://YOUR_USERNAME:NEW_TOKEN@github.com/m-anwarulkarim/kazi.git
```

তারপর `git pull` কাজ করবে।
