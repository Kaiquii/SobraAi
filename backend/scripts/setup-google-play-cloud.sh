#!/usr/bin/env bash
set -euo pipefail
umask 077

project=sobraai-play-integrity
account=sobraai-play-billing
address="$account@$project.iam.gserviceaccount.com"
topic=sobraai-play-billing-rtdn
subscription=sobraai-play-billing-prod
topic_path="projects/$project/topics/$topic"
subscription_path="projects/$project/subscriptions/$subscription"
key_dir="$HOME/.config/sobraai"
key_file="$key_dir/play-billing-prod.json"

gcloud projects describe "$project" --format='value(projectId)' >/dev/null
gcloud services enable androidpublisher.googleapis.com pubsub.googleapis.com iam.googleapis.com \
  --project="$project"

if ! gcloud iam service-accounts describe "$address" --project="$project" >/dev/null 2>&1; then
  gcloud iam service-accounts create "$account" --display-name='SobraAi Google Play Billing' \
    --project="$project"
fi
if ! gcloud pubsub topics describe "$topic" --project="$project" >/dev/null 2>&1; then
  gcloud pubsub topics create "$topic" --project="$project"
fi
if ! gcloud pubsub subscriptions describe "$subscription" --project="$project" >/dev/null 2>&1; then
  gcloud pubsub subscriptions create "$subscription" --topic="$topic_path" \
    --ack-deadline=60 --expiration-period=never --project="$project"
fi

gcloud pubsub subscriptions describe "$subscription" --project="$project" --format=json |
  python3 -c 'import json, sys
settings = json.load(sys.stdin)
if settings.get("topic") != sys.argv[1] or any(settings.get(k) for k in ("pushConfig", "bigqueryConfig", "cloudStorageConfig")):
    sys.exit("A assinatura existente precisa ser do tipo pull e usar o tópico do SobraAí.")' "$topic_path"

gcloud pubsub topics add-iam-policy-binding "$topic" --project="$project" \
  --member='serviceAccount:google-play-developer-notifications@system.gserviceaccount.com' \
  --role='roles/pubsub.publisher' --quiet >/dev/null
gcloud pubsub subscriptions add-iam-policy-binding "$subscription" --project="$project" \
  --member="serviceAccount:$address" --role='roles/pubsub.subscriber' --quiet >/dev/null

mkdir -p "$key_dir"
if [[ ! -f "$key_file" ]]; then
  managed_keys=$(gcloud iam service-accounts keys list --iam-account="$address" \
    --managed-by=user --project="$project" --format='value(name)')
  if [[ -n "$managed_keys" ]]; then
    printf 'Já existe uma chave para %s. Recupere o JSON privado antes de criar outra chave.\n' "$address" >&2
    exit 1
  fi
  gcloud iam service-accounts keys create "$key_file" --iam-account="$address" --project="$project"
fi
chmod 600 "$key_file"
python3 -c 'import json, sys
with open(sys.argv[1]) as key:
    settings = json.load(key)
if settings.get("type") != "service_account" or settings.get("client_email") != sys.argv[2] or not settings.get("private_key"):
    sys.exit("O arquivo privado não pertence à conta de serviço esperada.")' "$key_file" "$address"

printf 'Conta de serviço: %s\nTópico para a Play Console: %s\nAssinatura para a API: %s\nArquivo privado: %s\n' \
  "$address" "$topic_path" "$subscription_path" "$key_file"
