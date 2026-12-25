variable "libvirt_uri" {
  type    = string
  default = "qemu:///system"
}

variable "vm_name" {
  type    = string
  default = "sandbox-vm"
}

variable "vm_vcpu" {
  type    = number
  default = 2
}

variable "vm_memory_mb" {
  type    = number
  default = 3072
}

variable "vm_disk_gb" {
  type    = number
  default = 30
}

variable "vm_ip" {
  type    = string
  default = "192.168.150.10"
}

variable "vm_mac" {
  type    = string
  default = "52:54:00:37:00:01"
}

variable "network_name" {
  type    = string
  default = "sandbox-net"
}

variable "network_gateway" {
  type    = string
  default = "192.168.150.1"
}

variable "network_cidr" {
  type    = string
  default = "192.168.150.0/24"
}

variable "network_dhcp_start" {
  type    = string
  default = "192.168.150.100"
}

variable "network_dhcp_end" {
  type    = string
  default = "192.168.150.200"
}

variable "pool_name" {
  type    = string
  default = "sandbox"
}

variable "pool_path" {
  type    = string
  default = "/var/lib/libvirt/images/sandbox-runner"
}

variable "base_image_url" {
  type    = string
  default = "https://cloud.debian.org/images/cloud/trixie/latest/debian-13-genericcloud-amd64.qcow2"
}

variable "ssh_public_key_path" {
  type    = string
  default = "~/.ssh/sandbox_vm.pub"
}
