locals {
  ssh_public_key = trimspace(file(pathexpand(var.ssh_public_key_path)))
}

resource "libvirt_cloudinit_disk" "vm" {
  name = "${var.vm_name}-cloudinit"

  user_data = templatefile("${path.module}/cloud-init/user-data.yaml.tftpl", {
    hostname       = var.vm_name
    ssh_public_key = local.ssh_public_key
  })

  meta_data = yamlencode({
    instance-id    = var.vm_name
    local-hostname = var.vm_name
  })
}

resource "libvirt_volume" "cloudinit" {
  name = "${var.vm_name}-cloudinit.iso"
  pool = libvirt_pool.sandbox.name

  create = {
    content = {
      url = libvirt_cloudinit_disk.vm.path
    }
  }
}
