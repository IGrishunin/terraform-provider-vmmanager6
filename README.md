## Terraform provider for ISPsystem VMmanager 6 virtualization platform

В форке добавлена поддержка редактирования любых параметров ВМ без её пересоздания, кроме: preset; cluster; node; recipes
Добавлена возможность добавлять несколько дисков при создании ВМ
Удалены параметры disk_id; disk; ipv4_pools; ipv4_number
Вместо этого создан disks:
```
disks {
  disk_id     = disks.value.disk_id     // ID диска. Используется, если необходимо подключить существующий диск(после подключения он переходит под управление terraform)
  name        = disks.value.name        // Название диска
  size_mib    = disks.value.size_mib    // Размер в Мб
  boot_order  = disks.value.boot_order  // Порядковый номер загрузки
  bus         = disks.value.bus         // Шина подключения
  expand_part = disks.value.expand_part // Раздел для расширения
  storage     = disks.value.storage     // ID хранилища
  is_main     = disks.value.is_main     // Диск, являющийся основным
}
```
Добавлены
```anti_spoofing```