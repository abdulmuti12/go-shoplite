<?php

namespace Database\Seeders;

use Illuminate\Database\Console\Seeds\WithoutModelEvents;
use Illuminate\Database\Seeder;
use App\Models\Admin;
use App\Models\Customer;
use App\Models\Role;
use App\Models\Menu;



class AdminSeeder extends Seeder
{

   public function run(): void
    {
        $adminRole = Role::create(['name' => 'Super Admin']);
        $editorRole = Role::create(['name' => 'Editor']);

        $dashboard = Menu::create(['name' => 'Dashboard', 'route' => 'Dashboard', 'url' => 'dashboard']);
        $adminManagement = Menu::create(['name' => 'Admin', 'route' => 'admins', 'url' => 'dashboard/admin']);
        $productManagement = Menu::create(['name' => 'Product', 'route' => 'products', 'url' => 'dashboard/product']);
        $settings = Menu::create(['name' => 'Settings', 'route' => 'accounts', 'url' => 'dashboard/account']);
        $roleManagement = Menu::create(['name' => 'Role Management', 'route' => 'roles', 'url' => 'dashboard/role']);
        $categoryManagement = Menu::create(['name' => 'Category', 'route' => 'categories', 'url' => 'dashboard/category']);
        $brandManagement = Menu::create(['name' => 'Brand', 'route' => 'brands', 'url' => 'dashboard/brand']);
        $campaignManagement = Menu::create(['name' => 'Campaign ', 'route' => 'campaigns', 'url' => 'dashboard/campaign']);
        $pressRelease = Menu::create(['name' => 'Press', 'route' => 'press-releases', 'url' => 'dashboard/press-release']);
        $promotionManagement = Menu::create(['name' => 'Promotion', 'route' => 'promotions', 'url' => 'dashboard/promotion']);
        $customerManagement = Menu::create(['name' => 'Customer', 'route' => 'customers', 'url' => 'dashboard/customers']);
        $contactUs = Menu::create(['name' => 'Contact Us', 'route' => 'contact-us', 'url' => 'dashboard/contact-us']);
        $logoManagement = Menu::create(['name' => 'Logo Management', 'route' => 'logoes', 'url' => 'dashboard/logo']);
        $materialManagement = Menu::create(['name' => 'Material', 'route' => 'material', 'url' => 'dashboard/material']);
        $projectManagement = Menu::create(['name' => 'Project ', 'route' => 'projects', 'url' => 'dashboard/project']);

        $adminRole->menus()->attach([
            $dashboard->id,
            $adminManagement->id,
            $productManagement->id,
            $settings->id,
            $roleManagement->id,
            $categoryManagement->id,
            $brandManagement->id,
            $campaignManagement->id,
            $pressRelease->id,
            $promotionManagement->id,
            $customerManagement->id,
            $contactUs->id,
            $logoManagement->id,
            $materialManagement->id,
            $projectManagement->id,
        ]);

        $editorRole->menus()->attach([$dashboard->id]);

        $admin = Admin::create([
            'name' => 'Admin Satu',
            'email' => 'admin@example.com',
            'status' => 'Active',
            'password' => bcrypt('password'),
        ]);

        $customer = Customer::create([
            'name' => 'customer satu',
            'full_name' => 'customer satu',
            'email' => 'customer@example.com',
            'status' => 'active',
            'phone_number' => '08123456789',
            'password' => bcrypt('password'),
        ]);

        $admin->roles()->attach($adminRole->id);
    }
}
