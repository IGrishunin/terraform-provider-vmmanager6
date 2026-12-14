terraform {
  required_providers {
    vmmanager6 = {
      source  = "Igrishunin/vmmanager6"
      version = "=>1.0.0"
    }
  }
}

provider "vmmanager6" {
  pm_api_url      = "https://vmmanager.example.com/vm/v3"
  pm_email         = "admin"
  pm_password     = "secret"
  pm_api_token    = "Secret Token" # Опционально
  pm_tls_insecure = true           # если самоподписанный сертификат
  pm_timeout = 600                 # таймаут ожидания ответа провайдера от API
}